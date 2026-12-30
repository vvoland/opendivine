// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"testing"

	"gotest.tools/v3/assert"

	"grono.dev/opendivine/internal/game/osiris"
	"grono.dev/opendivine/pkg/assets/agentclass"
	"grono.dev/opendivine/pkg/assets/story"
)

func TestNPCScriptEvent(t *testing.T) {
	t.Parallel()

	actor := story.Value{Type: uint32(story.SymbolNPC), Text: "NPC_Visitor"}
	args := []story.Argument{{Variable: true, Slot: 0}, {Variable: true, Slot: 1}}
	signature := story.Signature{ParameterTypes: []uint32{actor.Type, 1}}
	s := &story.Story{Network: &story.Network{Tables: &story.Tables{Functions: []story.Function{
		{ID: 1, Type: story.FunctionEvent, Name: "NpcScriptEvent", Signature: signature},
		{Type: story.FunctionCall, Name: "Respond", Signature: signature},
	}}, Adaptors: []story.Adaptor{{Projection: []byte{0, 1}}}, Nodes: []story.Node{
		{Kind: story.NodeEvent, Name: "NpcScriptEvent", Arity: 2, Edges: []story.Edge{{Target: 2, Goal: 1}}},
		{Kind: story.NodeRule, Inputs: []story.Input{{Parent: 1, Adaptor: 1}}, Rule: &story.Rule{Actions: []story.Action{{Name: "Respond", Arguments: args}}}},
	}}, Goals: []story.Goal{{ID: 1}}}
	g := &Game{}
	n := &npc{name: "Visitor", data: &agentclass.NPC{Hidden: true, Program: []uint16{agentclass.OpEvent, 7, agentclass.OpScriptFrameStart, 2, agentclass.OpVisible, 1, agentclass.OpScriptFrameEnd, 2}}}
	e := &entryRules{Runtime: osiris.NewRuntime(s), actors: map[string]story.Value{"Visitor": actor}}
	g.talk.entries = e

	var got []story.Value

	e.Call = func(_ string, values []story.Value) { got = values; assert.Assert(t, n.startFrame(2)) }

	g.stepNPC(n)
	assert.DeepEqual(t, got, []story.Value{actor, {Type: 1, Bits: 7}})
	g.stepNPC(n)
	assert.Assert(t, !n.data.Hidden)
}
