// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"testing"

	"gotest.tools/v3/assert"

	"grono.dev/opendivine/pkg/assets/agentclass"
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
