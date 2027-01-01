// SPDX-License-Identifier: GPL-3.0-only

//go:build playtest && gamedata

package game

import (
	"testing"

	"path/filepath"

	"gotest.tools/v3/assert"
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
	for i := range g.insts {
		in := &g.insts[i]
		if in.ObjID != 1349 || in.X != 6706 {
			continue
		}
		for kind := 1338; kind <= 1343; kind++ {
			assert.Assert(t, in.Interactive)
			p.click(6730, 4896)
			assert.Equal(t, in.ObjID, kind)
		}
		assert.Equal(t, in.storyIndex, uint32(80))
		assert.Assert(t, !in.Interactive)
		assert.NilError(t, g.loadRegion(0))
		for _, restored := range g.insts {
			if restored.storyIndex == 80 {
				assert.Equal(t, restored.ObjID, 1343)
				assert.Assert(t, !restored.Interactive)
				return
			}
		}
		t.Fatal("missing dragon statue after reload")
	}
	t.Fatal("missing dragon statue")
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
