// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"image"
	"testing"

	"gotest.tools/v3/assert"

	"grono.dev/opendivine/internal/game/character"
	"grono.dev/opendivine/internal/game/collision"
	"grono.dev/opendivine/internal/game/osiris"
	"grono.dev/opendivine/pkg/assets/agentclass"
	"grono.dev/opendivine/pkg/assets/story"
)

func TestNPCFrameBoundaries(t *testing.T) {
	t.Parallel()

	// The wait operands resemble a frame header. Only frame 9 is real.
	p := &agentclass.NPC{Program: []uint16{4, 78, 8, 78, 9, 98, 3, 79, 9, 98, 12}}
	g := &Game{npcs: map[int][]npc{0: {{data: p}}}}
	assert.Assert(t, g.startNPCFrame(8) != nil)
	assert.NilError(t, g.startNPCFrame(9))

	n := &g.npcs[0][0]
	for range 4 {
		g.stepNPC(n)
	}

	assert.Equal(t, n.facing, 3)
}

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

func TestNPCSkipsDeadEnd(t *testing.T) {
	t.Parallel()

	g := &Game{walkGrid: collision.NewGrid()}
	// The entrance permits a diagonal exit, but once past the first cell
	// the actor would have to turn around to get out.
	for x := 544; x <= 736; x += 32 {
		for _, y := range []int{496, 560} {
			g.walkGrid.Stamp(collision.Cube{X: x, Y: y, Mask: collision.MaskStatic})
		}
	}

	g.walkGrid.Stamp(collision.Cube{X: 672, Y: 528, Mask: collision.MaskStatic})

	c := &character.Character{X: 512, Y: 528}
	n := &npc{actor: c, data: &agentclass.NPC{ID: 1, WalkSpeed: 4}, storyFrame: "walk"}

	cmd := []uint16{agentclass.OpMoveToLocation, 0}
	for i := 0; i < 200 && n.data.PC == 0; i++ {
		c.Moving = g.walkNPC(n, cmd, 832, 528, 0)
		assert.Assert(t, c.Y != 528 || c.X <= 544 || c.X > 672, "entered dead end at %g", c.X)
	}

	assert.Equal(t, c.X, 832.0)
	assert.Equal(t, c.Y, 528.0)
	assert.Equal(t, n.data.PC, len(cmd))
}

func TestNPCApproach(t *testing.T) {
	t.Parallel()

	g := &Game{walkGrid: collision.NewGrid(), player: &character.Character{X: 704, Y: 512}}
	n := &npc{actor: &character.Character{X: 512, Y: 512}, data: &agentclass.NPC{ID: 1, WalkSpeed: 4, Program: []uint16{
		agentclass.OpRunning, 1, agentclass.OpRunning, 1,
		agentclass.OpMoveToNPCInRange, 0, 2,
		agentclass.OpRunning, 0, agentclass.OpLookAtNPC, 0,
	}}}
	g.stepNPC(n)
	g.stepNPC(n)
	g.stepNPC(n)
	assert.Equal(t, n.actor.X, 520.0)

	g.player.X += 64
	for range 50 {
		g.stepNPC(n)
	}

	assert.Equal(t, g.player.X-n.actor.X, 32.0)
	assert.Assert(t, !n.data.Running)
	assert.Equal(t, n.facing, 12)
}

func TestNPCSavedCursor(t *testing.T) {
	t.Parallel()

	n := npc{sprites: &npcSprites{}, data: &agentclass.NPC{Program: []uint16{
		agentclass.OpSetLoopPoint, agentclass.OpLookAtNPC, agentclass.OpSetLoopPoint, agentclass.OpSetLoopPoint, agentclass.OpGoto, 1,
	}}}
	assert.Assert(t, n.validScriptCursor(&savedScript{PC: 3}))
	assert.Assert(t, n.validScriptCursor(&savedScript{PC: 1, Loop: 3}))
	assert.Assert(t, !n.validScriptCursor(&savedScript{PC: 2}))
	assert.Assert(t, !n.validScriptCursor(&savedScript{PC: 3, Loop: 2}))
}

func TestNPCPlayback(t *testing.T) {
	t.Parallel()
	// Smooth movement doubles pose holds except for 20-direction actions.
	for _, tc := range []struct {
		directions int
		flags      byte
		ticks      int
	}{
		{20, 0, 1}, {20, 1, 2}, {20, 2, 4},
		{9, 0, 2}, {9, 1, 4}, {9, 2, 8},
	} {
		var actor character.Character
		for range tc.ticks - 1 {
			actor.AdvancePlayback(tc.flags, tc.directions)
		}

		assert.Equal(t, actor.AnimIdx, 0)
		actor.AdvancePlayback(tc.flags, tc.directions)
		assert.Equal(t, actor.AnimIdx, 1)
	}

	actor := character.Character{AnimIdx: 3}
	assert.Equal(t, actor.PlaybackFrame(3, 0x10), 1)
	assert.Equal(t, actor.PlaybackFrame(3, 0), 0)
}

func TestScriptedHeroRun(t *testing.T) {
	t.Parallel()

	player := &character.Character{X: 512, Y: 512, ForceSlot: -1}
	g := &Game{player: player, walkGrid: collision.NewGrid(), cutaway: &exitScene{}}
	g.heroScript = npc{actor: player, scripted: true, data: &agentclass.NPC{WalkSpeed: 4, Program: []uint16{agentclass.OpRunning, 1, agentclass.OpMoveToNPCInRange, 1, 1}}}
	g.npcs = map[int][]npc{0: {{actor: &character.Character{X: 640, Y: 512, Frozen: true}, data: &agentclass.NPC{ID: 1}}}}
	g.advanceNPCs()
	g.advanceNPCs()
	assert.Assert(t, player.Moving && player.AnimSlot == 12)

	for range 24 {
		g.advanceNPCs()
	}

	assert.Assert(t, !player.Moving && player.AnimSlot == 0)
	assert.Equal(t, player.X, 640.0)
	assert.Equal(t, g.mover.X, player.X)
}

func TestNPCApproachDestination(t *testing.T) {
	t.Parallel()

	g := &Game{walkGrid: collision.NewGrid()}
	from, target := image.Pt(512, 512), image.Pt(704, 512)
	goal, ok := g.approachCell(from, target, 0)
	assert.Assert(t, ok)
	assert.Equal(t, goal, target)
	goal, ok = g.approachCell(from, target, 64)
	assert.Assert(t, ok)
	assert.Equal(t, goal, image.Pt(672, 512))
	g.walkGrid.Stamp(collision.Cube{X: goal.X, Y: goal.Y, Mask: collision.MaskStatic})
	goal, ok = g.approachCell(from, target, 64)
	assert.Assert(t, ok)
	assert.Equal(t, goal, image.Pt(672, 544))
}
