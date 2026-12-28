// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"testing"

	"gotest.tools/v3/assert"

	"grono.dev/opendivine/internal/testutils"
	"grono.dev/opendivine/pkg/assets/nsound"
)

func TestJoramsBasement(t *testing.T) {
	t.Parallel()

	dir := testutils.TestGameData(t)
	spawn, err := ReadSpawn(dir)
	assert.NilError(t, err)

	g, err := New(Config{
		GamedataDir: dir, Region: spawn.Region, PosX: spawn.X, PosY: spawn.Y,
		Class: "warm", Zoom: 1, Dir: -1, WalkFrame: -1, Slot: -1,
	})
	assert.NilError(t, err)

	walk := func(x, y float64) {
		t.Helper()

		for range 120 {
			vx, vy := g.mover.Update(x, y, true)

			g.player.X, g.player.Y = g.mover.X, g.mover.Y
			if vx == 0 && vy == 0 && !g.mover.Moving() {
				return
			}
		}

		t.Fatalf("still walking toward (%v, %v)", x, y)
	}

	// The ladder is out of reach at spawn. Walk around the stone wall.
	var sounds []nsound.Key

	g.playSound = func(k nsound.Key) { sounds = append(sounds, k) }
	assert.Assert(t, !g.tryInteract(9901, 58286))
	assert.Equal(t, len(sounds), 0)
	walk(10080, 58512)
	walk(9952, 58512)
	walk(9888, 58448)

	g.hasDest = true
	useEntrance(t, g, 9901, 58286, 8160, 3792)
	useEntrance(t, g, 8184, 3736, 9856, 58448)
	useEntrance(t, g, 9901, 58286, 8160, 3792)
	assert.DeepEqual(t, sounds, []nsound.Key{
		{Object: 2175, Event: nsound.Use},
		{Object: 2172, Event: nsound.Use},
		{Object: 2175, Event: nsound.Use},
	})

	walk(8064, 3904)
	assert.Assert(t, g.player.X < 8100 && g.player.Y > 3872)
}

func TestAbandonedHouseAndDukesGrave(t *testing.T) {
	t.Parallel()

	dir := testutils.TestGameData(t)
	g, err := New(Config{
		GamedataDir: dir, PosX: 11680, PosY: 2768,
		Class: "warm", Zoom: 1, Dir: -1, WalkFrame: -1, Slot: -1,
	})
	assert.NilError(t, err)

	// The abandoned house reuses both of Joram's sprites.
	useEntrance(t, g, 11720, 2720, 13440, 36112)
	useEntrance(t, g, 13486, 35950, 11680, 2768)

	// The Duke's grave is neither a ladder nor a hatch.
	g.player.X, g.player.Y = 21824, 4208
	useEntrance(t, g, 21776, 4154, 26560, 35504)
}

func useEntrance(t *testing.T, g *Game, x, y, wantX, wantY float64) {
	t.Helper()
	assert.Assert(t, g.tryInteract(x, y))
	assert.Equal(t, g.player.X, wantX)
	assert.Equal(t, g.player.Y, wantY)
	assert.Equal(t, g.mover.X, wantX)
	assert.Equal(t, g.mover.Y, wantY)
	assert.Assert(t, !g.hasDest && !g.mover.Moving())

	assert.Equal(t, g.camX, wantX)
	assert.Equal(t, g.camY, wantY)
}
