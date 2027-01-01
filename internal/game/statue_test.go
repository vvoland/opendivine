// SPDX-License-Identifier: GPL-3.0-only

//go:build playtest && gamedata

package game

import (
	"path/filepath"
	"testing"

	"gotest.tools/v3/assert"

	"grono.dev/opendivine/pkg/assets/nsound"
	"grono.dev/opendivine/pkg/assets/objects"
)

func playAt(t *testing.T, x, y float64) *playtest {
	t.Helper()

	g, err := New(Config{GamedataDir: "../../gamedata", Region: 0, PosX: x, PosY: y, Class: "warm", Zoom: 1, Dir: -1, WalkFrame: -1, Slot: -1})
	assert.NilError(t, err)
	p := &playtest{t: t, game: g}
	t.Cleanup(p.logFailure)
	p.step(0, 0)

	return p
}

func TestPlayStatueTurn(t *testing.T) {
	t.Parallel()
	p := playAt(t, 6688, 4944)

	g := p.game
	sounds := make(map[nsound.Key]int)
	g.playSound = func(key nsound.Key) { sounds[key]++ }
	g.Layout(1024, 768)

	hover := func() int { return g.worldTargetAt(512+6730-int(g.camX), 384+4896-int(g.camY)) }

	for i := range g.insts {
		in := &g.insts[i]
		if in.ObjID != 1349 || in.X != 6706 {
			continue
		}

		for kind := 1338; kind <= 1343; kind++ {
			assert.Assert(t, in.Interactive)
			assert.Equal(t, hover(), i)
			p.click(6730, 4896)
			assert.Equal(t, in.ObjID, kind)
		}

		assert.Equal(t, in.storyIndex, uint32(80))
		assert.Assert(t, !in.Interactive)
		assert.Equal(t, hover(), -1)
		assert.NilError(t, g.loadRegion(0))

		for _, restored := range g.insts {
			if restored.storyIndex == 80 {
				assert.Equal(t, restored.ObjID, 1343)
				assert.Assert(t, !restored.Interactive)
				assert.Equal(t, hover(), -1)
				checkStatueTrigger(t, p)
				assert.Equal(t, sounds[nsound.Key{Domain: nsound.Story, Object: 518}], 4)
				assert.Equal(t, sounds[nsound.Key{Object: 94}], 1)

				return
			}
		}

		t.Fatal("missing dragon statue after reload")
	}

	t.Fatal("missing dragon statue")
}

func checkStatueTrigger(t *testing.T, p *playtest) {
	t.Helper()

	g := p.game
	turn := func(x, y float64, count int) {
		i := g.objectAtWorld(x, y, true)
		assert.Assert(t, i >= 0)

		for range count {
			assert.Assert(t, g.insts[i].Interactive)
			p.click(x, y)
		}

		assert.Equal(t, g.insts[i].ObjID, 1343)
		assert.Assert(t, !g.insts[i].Interactive)
		assert.Equal(t, g.insts[i].state.Flags&objects.SWorldUse, uint32(0))
	}

	p.click(6688, 5040)
	p.click(6800, 4896)
	p.click(6912, 4880)
	p.click(7040, 4944)
	turn(7080, 4900, 5)
	p.click(7040, 5168)
	p.click(7008, 5232)
	turn(7032, 5232, 1)
	p.click(6784, 5248)
	p.click(6592, 5264)
	turn(6550, 5232, 9)

	statue, platform := g.storyObjects[16], g.storyObjects[17]

	assert.Equal(t, g.effects.Quake, 2)
	assert.Assert(t, statue != nil && !statue.hidden())
	assert.Assert(t, platform != nil && platform.locked() && !platform.Interactive)

	base := statue.Elev

	for range 32 {
		p.step(0, 0)
		assert.Equal(t, statue.Elev, base)
	}

	assert.Assert(t, !platform.locked())
	assert.Equal(t, g.effects.Quake, 0)

	for tick := 1; tick <= 32; tick++ {
		p.step(0, 0)
		assert.Assert(t, !statue.hidden())
		assert.Equal(t, statue.Elev-base, min(tick*(tick+1)/2, 512-base))
		assert.Assert(t, !platform.Interactive)

		if tick == 10 {
			path := filepath.Join(t.TempDir(), "rising.json")
			assert.NilError(t, g.save(path))
			loaded, err := loadGame(g.cfg, path)
			assert.NilError(t, err)

			p.game, g = loaded, loaded
			statue, platform = g.storyObjects[16], g.storyObjects[17]
			assert.Equal(t, statue.Elev-base, 55)
			assert.Equal(t, len(g.effects.Bolts), 4)

			for _, bolt := range g.effects.Bolts {
				assert.Equal(t, bolt.To, statue.storyIndex)
				assert.Equal(t, g.storyObjects[bolt.From].ObjID, 1343)
			}
		}
	}

	p.step(0, 0)
	assert.Assert(t, statue.hidden())
	assert.Equal(t, len(g.effects.Bolts), 0)
	assert.Assert(t, platform.Interactive)
	p.click(6784, 5152)
	p.click(6848, 5120)
	p.click(6896, 5050)
	assert.Equal(t, g.player.X, 6464.0)
	assert.Equal(t, g.player.Y, 37488.0)
	p.click(6500, 37376)
	assert.Equal(t, g.player.X, 6784.0)
	assert.Equal(t, g.player.Y, 5072.0)
	assert.NilError(t, g.loadRegion(0))
	p.click(6896, 5050)
	assert.Equal(t, g.player.Y, 37488.0)
}

func TestPlayPentagramCandle(t *testing.T) {
	t.Parallel()
	p := playAt(t, 7504, 38928)
	g := p.game
	i := g.objectAtWorld(7560, 38851, true)
	assert.Assert(t, i >= 0)
	in := &g.insts[i]

	const burning = "Nr pentagram candles burning"

	assert.Equal(t, in.ObjID, 2991)
	p.click(7560, 38851)
	assert.Equal(t, in.ObjID, 2981)
	assert.Equal(t, g.counters[burning], 1)
	path := filepath.Join(t.TempDir(), "candle.json")
	assert.NilError(t, g.save(path))
	loaded, err := loadGame(g.cfg, path)
	assert.NilError(t, err)
	assert.Equal(t, loaded.counters[burning], 1)
	p.game = loaded
	x, y := float64(in.X+in.SpriteW/2), float64(in.Y-in.Elev+in.SpriteH/2)
	i = loaded.objectAtWorld(x, y, true)
	assert.Assert(t, i >= 0)
	assert.Equal(t, loaded.insts[i].ObjID, 2981)
	p.click(x, y)
	assert.Equal(t, loaded.insts[i].ObjID, 2991)
	assert.Equal(t, loaded.counters[burning], 0)
}

func TestPlayFifthFlame(t *testing.T) {
	t.Parallel()
	p := playAt(t, 7616, 38928)
	wicks := [][2]float64{{7614, 38841}, {7669, 38854}, {7636, 38884}, {7579, 38883}, {7560, 38851}}

	for round := range 2 {
		g := p.game
		skeleton := g.sceneActor("Catacombs Skeleton")
		assert.Assert(t, skeleton != nil)
		assert.Equal(t, skeleton.data.Hidden, round == 0)

		for i, pt := range wicks {
			p.click(pt[0], pt[1])

			lit := 0

			for _, in := range g.insts {
				if in.storyIndex >= 152 && in.storyIndex <= 156 && in.ObjID == 2981 {
					lit++
				}
			}

			want := i + 1
			if round == 0 && want == len(wicks) {
				want = 0
			}

			assert.Equal(t, lit, want, "round %d wick %d", round, i)
			assert.Equal(t, skeleton.data.Hidden, round == 0 && i < 4)
		}

		if round == 0 {
			path := filepath.Join(t.TempDir(), "summoned.json")
			assert.NilError(t, g.save(path))
			loaded, err := loadGame(g.cfg, path)
			assert.NilError(t, err)

			p.game = loaded
		}
	}

	n := p.game.sceneActor("Catacombs Skeleton")
	start := n.actor.Y

	for range 32 {
		p.step(0, 1)
	}

	assert.Assert(t, n.actor.Y > start && n.actor.Y < p.game.player.Y)
}
