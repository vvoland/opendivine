// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"image"
	"testing"

	"gotest.tools/v3/assert"
	"grono.dev/opendivine/internal/game/character"
)

func TestRoofFade(t *testing.T) {
	t.Parallel()

	g := &Game{player: &character.Character{}, rooms: []byte{0, 4}, roofs: []buildingRoof{{opacity: -1}}}
	r := &g.roofs[0]
	// The entrance is in the next cell, beyond the roof image itself.
	r.Bounds = image.Rect(0, 0, cellPx, cellPx)

	g.updateRoofs()
	assert.Equal(t, r.opacity, 15)

	g.player.X = cellPx
	for range 6 {
		g.updateRoofs()
	}

	assert.Equal(t, r.opacity, 9)

	g.player.X = 0
	g.updateRoofs()
	assert.Equal(t, r.opacity, 10)

	g.player.X = cellPx
	for range 10 {
		g.updateRoofs()
	}

	assert.Equal(t, r.opacity, 0)

	g.player.X = 0
	for range 15 {
		g.updateRoofs()
	}

	assert.Equal(t, r.opacity, 15)
}

func TestRoofDiagonalEntrance(t *testing.T) {
	t.Parallel()

	g := &Game{player: &character.Character{X: 32, Y: 32}, rooms: []byte{0x14}, roofs: []buildingRoof{{opacity: -1}}}
	r := &g.roofs[0]
	assert.Assert(t, g.roofHidden(r))
	g.player.Y++
	assert.Assert(t, !g.roofHidden(r))
	g.rooms[0] = 0x24
	assert.Assert(t, g.roofHidden(r))
	g.player.Y--
	assert.Assert(t, !g.roofHidden(r))
}
