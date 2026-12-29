// SPDX-License-Identifier: GPL-3.0-only

package osiris

import (
	"testing"

	"gotest.tools/v3/assert"
	"grono.dev/opendivine/pkg/assets/story"
)

func TestEventJoinsAndGoalTransition(t *testing.T) {
	t.Parallel()
	// Enter(who) AND Owns(what,who) AND NOT Blocked(what) ->
	// Report(who); Use(what); complete. The child handles the next Enter.
	integer := func(n uint32) story.Value { return story.Value{Type: 1, Bits: n} }
	variable := func(slot byte) story.Argument { return story.Argument{Variable: true, Slot: slot} }
	report := func(arg story.Argument) story.Action {
		return story.Action{Name: "Report", Arguments: []story.Argument{arg}}
	}
	input := func(parent, adaptor uint32) story.Input { return story.Input{Parent: parent, Adaptor: adaptor} }
	unary := story.Signature{ParameterTypes: []uint32{1}}
	s := &story.Story{Network: &story.Network{Tables: &story.Tables{Functions: []story.Function{
		{ID: 1, Type: story.FunctionEvent, Name: "Enter", Signature: unary},
		{ID: 7, Type: story.FunctionProc, Name: "Use", Signature: unary},
		{Type: story.FunctionCall, Name: "Report", Signature: unary},
	}}, Adaptors: []story.Adaptor{{Projection: []byte{1}}, {Projection: []byte{0, 1}}, {Projection: []byte{0}}}, Nodes: []story.Node{
		{Kind: story.NodeEvent, Name: "Enter", Arity: 1, Edges: []story.Edge{{Target: 9, Goal: 2}, {Target: 4, Side: 1, Goal: 1}}},
		{Kind: story.NodeFact, Name: "Owns", Database: 1},
		{Kind: story.NodeFact, Name: "Blocked", Database: 2},
		{Kind: story.NodeAnd, Inputs: []story.Input{input(1, 1), input(2, 2)}, Edges: []story.Edge{{Target: 5, Side: 1, Goal: 1}}},
		{Kind: story.NodeNotAnd, Inputs: []story.Input{input(4, 2), input(3, 3)}, Edges: []story.Edge{{Target: 6, Goal: 1}}},
		{Kind: story.NodeRule, Inputs: []story.Input{input(5, 2)}, Rule: &story.Rule{Actions: []story.Action{report(variable(1)), {Name: "Use", Arguments: []story.Argument{variable(0)}}, {Goal: 1}}}},
		{Kind: story.NodeEvent, Name: "Use", Arity: 1, Edges: []story.Edge{{Target: 8, Goal: 1}}},
		{Kind: story.NodeRule, Inputs: []story.Input{input(7, 3)}, Rule: &story.Rule{Actions: []story.Action{report(variable(0))}}},
		{Kind: story.NodeRule, Inputs: []story.Input{input(1, 3)}, Rule: &story.Rule{Actions: []story.Action{report(story.Argument{Value: integer(99)})}}},
	}}, Databases: []story.Database{{Rows: [][]story.Value{{integer(6), integer(2)}, {integer(8), integer(3)}}}, {Rows: [][]story.Value{{integer(6)}}}}, Goals: []story.Goal{{ID: 1, Children: []uint32{2}}, {ID: 2, Parents: []uint32{1}, State: 1, Flags: 2}}}
	r := NewRuntime(s)

	var calls []uint32

	r.Call = func(_ string, args []story.Value) { calls = append(calls, args[0].Bits) }
	assert.NilError(t, r.Emit("Enter", integer(2)))
	assert.Equal(t, len(calls), 0)
	assert.NilError(t, r.Emit("Enter", integer(3)))
	assert.DeepEqual(t, calls, []uint32{3, 8})
	assert.NilError(t, r.Emit("Enter", integer(3)))
	assert.DeepEqual(t, calls, []uint32{3, 8, 99})
}
