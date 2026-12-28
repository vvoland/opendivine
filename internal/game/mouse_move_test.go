// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"testing"

	"gotest.tools/v3/assert"

	"grono.dev/opendivine/internal/game/character"
	"grono.dev/opendivine/pkg/assets/objects"
)

func TestMouseSteering(t *testing.T) {
	t.Parallel()

	g := Game{winW: 1280, winH: 800, zoom: 2, camX: 1000, camY: 1000}
	// The 180/240 offset is exactly 300 screen pixels from center.
	assert.Assert(t, !g.mouseMove(820, 640, 1))
	assert.Equal(t, g.destX, 1090.0)
	assert.Equal(t, g.destY, 1120.0)

	g.camX += 4
	assert.Assert(t, g.mouseMove(822, 640, 2))
	assert.Equal(t, g.destX, 1095.0)

	// Releasing stops running, but a click still walks to the last target.
	assert.Assert(t, !g.mouseMove(640, 400, 0))
	assert.Assert(t, g.hasDest)
	assert.Equal(t, g.destX, 1095.0)
	assert.Equal(t, g.destY, 1120.0)
}

func TestChestClickKeepsInspectionTarget(t *testing.T) {
	t.Parallel()

	g := Game{player: &character.Character{}, insts: []objectInst{{ColliderIdx: -1, SpriteW: 10, SpriteH: 10}}}
	chest := &g.insts[0]
	cat := objects.Object{FlagsA: objects.SChest | objects.SClosed}
	classifyInteraction(chest, &cat, cat.State())
	g.clickWorld(5, 5)
	assert.Assert(t, !chest.Open)
	assert.Equal(t, g.objectAtWorld(5, 5, true), 0)
	assert.Assert(t, !g.hasDest)
}

func TestHeldDoorClickUsesOnceWithoutSteering(t *testing.T) {
	t.Parallel()

	g := Game{
		winW: 800, winH: 600, zoom: 1,
		player: &character.Character{},
		insts:  []objectInst{{Interactive: true, ToggleCollider: true, ColliderIdx: -1, SpriteW: 10, SpriteH: 10}},
	}
	assert.Assert(t, !g.mouseMove(400, 300, 1))
	assert.Assert(t, !g.mouseMove(400, 300, 2))
	assert.Assert(t, !g.mouseMove(700, 300, 3))
	assert.Assert(t, g.insts[0].Open)
	assert.Assert(t, !g.hasDest)
}
