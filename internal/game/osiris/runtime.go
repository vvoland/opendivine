// SPDX-License-Identifier: GPL-3.0-only

package osiris

import (
	"fmt"
	"slices"

	"grono.dev/opendivine/pkg/assets/story"
)

// Runtime evaluates event-driven rules against the current story databases.
// A procedure is another event, but its rules run before the next action.
type Runtime struct {
	story     *story.Story
	functions map[string][]story.Function
	symbols   map[string]story.Symbol
	Active    map[uint32]bool
	// Only changed databases need to be saved. Startup rows remain immutable.
	Changes map[uint32][][]story.Value
	Call    func(string, []story.Value)
	// Live relations replace stored rows, including when the relation is empty.
	Live map[string]func() [][]story.Value
}

func NewRuntime(s *story.Story) *Runtime {
	r := &Runtime{
		story: s, functions: make(map[string][]story.Function),
		symbols: make(map[string]story.Symbol), Active: make(map[uint32]bool),
		Changes: make(map[uint32][][]story.Value), Live: make(map[string]func() [][]story.Value),
	}
	for _, f := range s.Network.Tables.Functions {
		r.functions[f.Name] = append(r.functions[f.Name], f)
	}

	for _, sym := range s.Network.Tables.Symbols {
		r.symbols[sym.Name] = sym
	}
	// Startup is already initialized: replaying INIT would duplicate game calls.
	for _, g := range s.Goals {
		if len(g.Parents) == 0 && g.State == 0 && g.Flags == 0 {
			r.Active[g.ID] = true
		}
	}

	return r
}

func (r *Runtime) rows(n *story.Node) ([][]story.Value, bool) {
	if n.Kind != story.NodeFact {
		return nil, false
	}

	if live := r.Live[n.Name]; live != nil {
		return live(), true
	}

	if n.Database == 0 || int(n.Database) > len(r.story.Databases) {
		return nil, false
	}

	if rows, ok := r.Changes[n.Database]; ok {
		return rows, true
	}

	return r.story.Databases[n.Database-1].Rows, true
}

// FirstInt reads the first integer field after a key from the current facts,
// including any changes made by story actions or restored from a save.
func (r *Runtime) FirstInt(name string, key story.Value) (int, bool) {
	for _, f := range r.functions[name] {
		n := r.node(f.ID)
		if n == nil {
			continue
		}

		rows, _ := r.rows(n)
		for _, row := range rows {
			if len(row) >= 2 && row[0] == key && !row[1].Null && row[1].Type == 1 {
				return int(int32(row[1].Bits)), true
			}
		}
	}

	return 0, false
}

func (r *Runtime) update(n *story.Node, args []story.Value, remove bool, depth int) {
	rows, ok := r.rows(n)
	if !ok || r.Live[n.Name] != nil {
		return
	}

	i := slices.IndexFunc(rows, func(row []story.Value) bool { return slices.Equal(row, args) })
	if (remove && i < 0) || (!remove && i >= 0) {
		return
	}

	rows = slices.Clone(rows)
	if remove {
		rows = slices.Delete(rows, i, i+1)
	} else {
		rows = append(rows, args)
	}

	r.Changes[n.Database] = rows
	// A newly asserted fact can itself be the first condition of a rule.
	// Publish the row before firing so nested calls see it and deduplicate it.
	if !remove {
		r.forward(n, args, depth+1)
	}
}

func (r *Runtime) Restore(active []uint32, changes map[uint32][][]story.Value) error {
	for id, rows := range changes {
		if id == 0 || int(id) > len(r.story.Databases) {
			return fmt.Errorf("invalid story database %d", id)
		}

		for _, row := range rows {
			if !accepts(r.story.Databases[id-1].ColumnTypes, row) {
				return fmt.Errorf("invalid saved row in database %d", id)
			}
		}
	}

	if active != nil {
		clear(r.Active)

		for _, id := range active {
			if id == 0 || int(id) > len(r.story.Goals) || r.Active[id] {
				return fmt.Errorf("invalid active goal %d", id)
			}

			r.Active[id] = true
		}
	}

	if changes != nil {
		r.Changes = changes
	}

	return nil
}

func (r *Runtime) complete(id uint32, depth int) {
	if !r.Active[id] {
		return
	}

	delete(r.Active, id)
	g := r.story.Goals[id-1]
	r.run(g.Exit, nil, depth+1)

	for _, child := range g.Children {
		c := r.story.Goals[child-1]
		// Multiple parents can require different enablement policies.
		if len(c.Parents) != 1 || c.Parents[0] != id || c.State != 1 || c.Flags != 2 || r.Active[child] {
			continue
		}

		r.Active[child] = true
		r.run(c.Init, nil, depth+1)
	}
}

func (r *Runtime) run(actions []story.Action, slots []story.Value, depth int) {
	// Bound recursive procedures and malformed goal cycles.
	if depth > 64 {
		return
	}

	for _, a := range actions {
		if a.Name == "" {
			if a.Goal > 0 {
				r.complete(uint32(a.Goal), depth)
			}

			continue
		}

		args := make([]story.Value, len(a.Arguments))
		for i, p := range a.Arguments {
			args[i] = p.Value
			if p.Variable {
				if int(p.Slot) >= len(slots) || slots[p.Slot].Type == 0 {
					return
				}

				args[i] = slots[p.Slot]
			}
		}

		f, ok := r.function(a.Name, args)
		if !ok {
			continue
		}

		n := r.node(f.ID)
		switch f.Type {
		case story.FunctionProc:
			if !a.Negate && n != nil && n.Kind == story.NodeEvent {
				r.forward(n, args, depth+1)
			}
		case story.FunctionDatabase:
			if n != nil {
				r.update(n, args, a.Negate, depth)
			}
		case story.FunctionCall:
			if !a.Negate && r.Call != nil {
				r.Call(a.Name, args)
			}
		}
	}
}
