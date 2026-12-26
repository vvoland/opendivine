// SPDX-License-Identifier: GPL-3.0-only

package osiris

import (
	"fmt"
	"slices"

	"grono.dev/opendivine/pkg/assets/story"
)

// BindDirect registers one installed event and its direct, constant-only rules.
// A goal may change state between assertions, so check it at delivery time.
// The receiver must treat the compiled actions as read-only.
func (n *Network) BindDirect(s *story.Story, name string, types []Type, active func(uint32) bool, deliver func(uint32, []story.Action)) (Handle, error) {
	net := s.Network
	for _, f := range net.Tables.Functions {
		if f.Type != story.FunctionEvent || f.Name != name {
			continue
		}

		if !slices.EqualFunc(f.Signature.ParameterTypes, types, func(a uint32, b Type) bool { return a == uint32(b) }) {
			continue
		}

		if f.ID == 0 || f.ID > uint32(len(net.Nodes)) {
			return 0, fmt.Errorf("event %s: invalid node %d", name, f.ID)
		}

		event := net.Nodes[f.ID-1]
		if event.Kind != story.NodeEvent || event.Name != name || int(event.Arity) != len(types) {
			return 0, fmt.Errorf("event %s: mismatched node %d", name, f.ID)
		}

		handle, err := NewValue(TypeFunction, f.ID)
		if err != nil {
			return 0, err
		}

		memory, err := n.RegisterEvent(handle, len(types))
		if err != nil {
			return 0, err
		}

		for _, edge := range event.Edges {
			target := net.Nodes[edge.Target-1]
			if target.Kind != story.NodeRule {
				continue
			}

			// A rule can declare unused slots. Only projected columns and
			// actions that read variables require binding them.
			input := net.Adaptors[target.Inputs[0].Adaptor-1]

			constants, ok := directConstants(net.Tables.Symbols, input, types)
			if !ok || !constantActions(target.Rule.Actions) {
				continue
			}

			memory.listen(&directRule{
				goal: edge.Goal, types: f.Signature.ParameterTypes, constants: constants,
				actions: target.Rule.Actions, active: active, deliver: deliver,
			})
		}

		return handle, nil
	}

	return 0, fmt.Errorf("%w: %s%v", ErrUnknownEvent, name, types)
}

// An unused column may be a wildcard. Never treat a missing symbol, binding
// or unsupported comparison as a wildcard.
func directConstants(symbols []story.Symbol, input story.Adaptor, types []Type) (Tuple, bool) {
	if len(input.Remap) != 0 || len(input.Projection) != len(types) {
		return nil, false
	}

	for _, col := range input.Projection {
		if col != 0xff {
			return nil, false
		}
	}

	constants := make(Tuple, len(types))
	for _, c := range input.Constants {
		if int(c.Column) >= len(types) || c.Value.Type != uint32(types[c.Column]) || constants[c.Column] != 0 {
			return nil, false
		}

		for _, sym := range symbols {
			if uint32(sym.Type) == c.Value.Type && sym.Name == c.Value.Text {
				value, err := NewValue(Type(sym.Type), sym.ID)
				if err != nil {
					return nil, false
				}

				constants[c.Column] = value

				break
			}
		}

		if constants[c.Column] == 0 {
			return nil, false
		}
	}

	return constants, true
}

func constantActions(actions []story.Action) bool {
	for _, action := range actions {
		for _, arg := range action.Arguments {
			if arg.Variable {
				return false
			}
		}
	}

	return true
}

type directRule struct {
	goal      uint32
	types     []uint32
	constants Tuple
	actions   []story.Action
	active    func(uint32) bool
	deliver   func(uint32, []story.Action)
}

func (r *directRule) inserted(args Tuple) {
	for i, want := range r.constants {
		if uint32(args[i].Type()) != r.types[i] || (want != 0 && args[i] != want) {
			return
		}
	}

	if r.active(r.goal) {
		r.deliver(r.goal, r.actions)
	}
}

func (*directRule) removed(Tuple) {}
