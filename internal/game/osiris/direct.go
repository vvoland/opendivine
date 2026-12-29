// SPDX-License-Identifier: GPL-3.0-only

package osiris

import (
	"fmt"
	"slices"

	"grono.dev/opendivine/pkg/assets/story"
)

func (r *Runtime) Symbol(v story.Value) (uint32, bool) {
	sym, ok := r.symbols[v.Text]
	return sym.ID, ok && !v.Null && uint32(sym.Type) == v.Type
}

// Lookup translates an engine ID to the typed literal used in the story.
func (r *Runtime) Lookup(kind story.SymbolType, id uint32) (story.Value, bool) {
	for _, sym := range r.story.Network.Tables.Symbols {
		if sym.Type == kind && sym.ID == id {
			return story.Value{Type: uint32(kind), Text: sym.Name}, true
		}
	}

	return story.Value{}, false
}

func accepts(types []uint32, args []story.Value) bool {
	return slices.EqualFunc(types, args, func(t uint32, v story.Value) bool { return !v.Null && t == v.Type })
}

func (r *Runtime) function(name string, args []story.Value) (story.Function, bool) {
	for _, f := range r.functions[name] {
		if accepts(f.Signature.ParameterTypes, args) {
			return f, true
		}
	}

	return story.Function{}, false
}

func (r *Runtime) node(id uint32) *story.Node {
	if id == 0 || int(id) > len(r.story.Network.Nodes) {
		return nil
	}

	return &r.story.Network.Nodes[id-1]
}

// Emit delivers one typed event. Never infer an overload from arity alone.
func (r *Runtime) Emit(name string, args ...story.Value) error {
	f, ok := r.function(name, args)

	n := r.node(f.ID)
	if !ok || f.Type != story.FunctionEvent || n == nil || n.Kind != story.NodeEvent || n.Name != name || int(n.Arity) != len(args) {
		return fmt.Errorf("%w: %s%v", ErrUnknownEvent, name, args)
	}

	r.forward(n, args, 0)

	return nil
}
