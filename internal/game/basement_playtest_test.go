// SPDX-License-Identifier: GPL-3.0-only

//go:build playtest && gamedata

package game

import (
	"testing"

	"gotest.tools/v3/assert"
)

func TestPlayStartupNPCs(t *testing.T) {
	t.Parallel()

	worlds, err := loadNPCs("../../gamedata")
	assert.NilError(t, err)

	for region, actors := range worlds {
		t.Logf("world %d: %d NPCs", region, len(actors))
	}

	// Simon starts hidden; Goemoe uses a class named Aron.
	seen := make(map[string]npc)
	for _, n := range worlds[0] {
		seen[n.name] = n
	}

	for _, name := range []string{"Joram", "George", "Goemoe", "Lanilor", "Mardaneus"} {
		c := seen[name].actor
		assert.Assert(t, c != nil && c.StandingSprite != nil, "missing %s", name)
	}

	assert.Assert(t, seen["Hero"].actor == nil && seen["Simon"].actor == nil)
	assert.Assert(t, seen["George"].actor.StandingSprite != seen["Joram"].actor.StandingSprite)

	// These named foot positions correspond to the startup cells. Using
	// the grid origin instead puts Joram partly behind the wall.
	for _, name := range []string{"Joram", "George", "Goemoe"} {
		spawn, err := readSpawn("../../gamedata", "stps_"+name)
		assert.NilError(t, err)
		assert.Equal(t, seen[name].actor.X, spawn.X)
		assert.Equal(t, seen[name].actor.Y, spawn.Y)
	}
}

// TestPlayBasementExit needs the installed world, not a synthetic corridor.
// A camera change alone must not pass: walk away from the landing upstairs.
func TestPlayBasementExit(t *testing.T) {
	t.Parallel()

	const dir = "../../gamedata"

	spawn, err := ReadSpawn(dir)
	assert.NilError(t, err)

	g, err := New(Config{
		GamedataDir: dir, Region: spawn.Region, PosX: spawn.X, PosY: spawn.Y,
		Class: "warm", Zoom: 1, Dir: -1, WalkFrame: -1, Slot: -1,
	})
	assert.NilError(t, err)

	p := playtest{t: t, game: g}
	t.Cleanup(p.logFailure)

	// Walk around the end of the stone wall, then up to the ladder.
	p.click(10080, 58512)
	p.click(9952, 58512)
	p.click(9888, 58448)
	assert.Assert(t, g.player.Y > 58000)

	p.click(9901, 58286)
	assert.Equal(t, g.player.X, 8160.0)
	assert.Equal(t, g.player.Y, 3792.0)

	x, y := g.player.CameraTarget()
	assert.Equal(t, g.camX, x)
	assert.Equal(t, g.camY, y)

	// Use the exposed hatch behind the table, then climb back up.
	assert.Assert(t, !g.talk.Active())
	p.click(8184, 3736)
	assert.Equal(t, g.player.X, 9856.0)
	assert.Equal(t, g.player.Y, 58448.0)
	p.click(9901, 58286)
	assert.Assert(t, g.player.Y < 3824)

	p.click(8064, 3904)
	assert.Assert(t, g.player.X < 8100 && g.player.Y > 3872)
	assert.Assert(t, g.talk.Active())
	assert.Equal(t, g.talk.speaker, "Joram")
	assert.Equal(t, g.talk.Answer().Index, uint32(7194))
	assert.Assert(t, len(g.talk.Answer().Text) > 0)

	// The short route through the greeting: leave, thank him, goodbye.
	g.talk.Choose(2)
	assert.Equal(t, g.talk.Answer().Index, uint32(7228))
	g.talk.Choose(0)
	assert.Equal(t, g.talk.Answer().Index, uint32(7234))
	g.talk.Choose(1)
	p.step(0, 0)
	assert.Assert(t, !g.talk.Active())

	// Crossing the threshold again must not restart the completed greeting.
	p.click(8160, 3792)
	p.click(8064, 3904)
	assert.Assert(t, !g.talk.Active())

	// The street exit is in the slanted west wall, not by the barrels.
	p.click(7728, 3984)

	idx := g.objectAtWorld(7670, 3936, true)
	assert.Assert(t, idx >= 0)

	door := &g.insts[idx]
	assert.Assert(t, door.ToggleCollider && !door.Open)
	p.click(7670, 3936)
	assert.Assert(t, door.Open)
	p.click(7552, 3920)

	// A click on a distant NPC still sets a walk target. Test a nearby
	// click separately, without claiming a walk from the street to the shop.
	g.clickWorld(7456, 5650)
	assert.Assert(t, !g.talk.Active() && g.hasDest)
	x, y = g.player.X, g.player.Y
	g.player.X, g.player.Y = 7510, 5700
	g.clickWorld(7456, 5650)
	assert.Assert(t, g.talk.Active() && !g.hasDest)
	assert.Equal(t, g.talk.speaker, "George")
	assert.Equal(t, g.talk.Answer().Index, uint32(2457))
	assert.Equal(t, g.talk.ReplyCount(), 3)
	g.talk.Close()
	g.player.X, g.player.Y = x, y

	for _, r := range g.namedRegions[0].Records {
		if r.Name == "house_joram" {
			assert.Assert(t, !r.Contains(g.player.X, g.player.Y))
			return
		}
	}

	t.Fatal("missing house_joram boundary")
}

// The abandoned house reuses both sprites. Neither end should lead to Joram.
func TestPlayAbandonedHouseLadder(t *testing.T) {
	t.Parallel()

	g, err := New(Config{
		GamedataDir: "../../gamedata", PosX: 11680, PosY: 2768,
		Class: "warm", Zoom: 1, Dir: -1, WalkFrame: -1, Slot: -1,
	})
	assert.NilError(t, err)

	p := playtest{t: t, game: g}
	p.click(11720, 2720)
	assert.Equal(t, g.player.X, 13440.0)
	assert.Equal(t, g.player.Y, 36112.0)

	p.click(13486, 35950)
	assert.Equal(t, g.player.X, 11680.0)
	assert.Equal(t, g.player.Y, 2768.0)
}
