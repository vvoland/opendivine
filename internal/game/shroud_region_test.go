// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"bytes"
	"image"
	"os"
	"path/filepath"
	"testing"

	"gotest.tools/v3/assert"

	"grono.dev/opendivine/internal/game/character"
	"grono.dev/opendivine/pkg/assets/region"
)

func TestShroudSurfaceTransition(t *testing.T) {
	t.Parallel()

	s := &shroud{levels: make([]shroudCorner, shroudWidth*shroudHeight)}
	s.levels[512*shroudWidth+100] = 3 // partially explored before masking
	g := Game{player: &character.Character{Y: 0x8000 - 1}, shrouds: map[int]*shroud{0: s}}

	var renderer shroudRenderer
	renderer.takeUpload(s) // initial map upload
	g.updateShroud()

	// The surface hides rows 512–639, including the last corner column.
	strip := image.Rect(0, 512, shroudWidth, 640)
	area, _ := renderer.takeUpload(s)
	assert.Equal(t, area, strip)

	right := func(row int) byte { return s.levels[row*shroudWidth+worldCellsX].darkness() }
	assert.Equal(t, right(511), byte(0))
	assert.Equal(t, right(512), byte(15))
	assert.Equal(t, right(639), byte(15))
	assert.Equal(t, right(640), byte(0))

	g.player.Y = 0x8000
	g.updateShroud()

	area, _ = renderer.takeUpload(s)
	assert.Equal(t, area, strip)
	assert.Equal(t, right(512), byte(0))
	assert.Equal(t, right(639), byte(0))
	assert.Equal(t, s.levels[512*shroudWidth+100].darkness(), byte(15))
}

func TestShroudDungeonTransition(t *testing.T) {
	t.Parallel()

	g := Game{
		gameDir: t.TempDir(),
		player:  &character.Character{X: 100 * cellPx, Y: 700 * cellPx},
		shrouds: map[int]*shroud{},
	}

	const center = 700*shroudWidth + 100

	data := bytes.Repeat([]byte{0x0f}, 1+shroudWidth*shroudHeight)
	data[0] = 0
	data[1+center] = 0x1f // protected, even at the hero's feet
	data[1+center+4] = 0  // previously explored
	data[1+center+5] = 0x1f
	dir := filepath.Join(g.gameDir, "main", "startup")
	assert.NilError(t, os.MkdirAll(dir, 0o755))
	assert.NilError(t, os.WriteFile(filepath.Join(dir, "shroud.x0"), data, 0o644))
	g.updateShroud()
	s := g.shrouds[0]
	assert.Assert(t, s.levels[center].isProtected())
	assert.Equal(t, s.levels[center].darkness(), byte(15))

	// The entrance is much wider than the area where sight can clear fog.
	box := func(half int) region.Record {
		left, right := float64((100-half)*cellPx), float64((100+half)*cellPx)

		return region.Record{Vertices: []region.Vertex{
			{X: left, Y: 690 * cellPx}, {X: right, Y: 690 * cellPx},
			{X: right, Y: 710 * cellPx}, {X: left, Y: 710 * cellPx},
		}}
	}
	g.namedRegions[dungeonRegionTable] = &region.File{Tag: region.SubTagDungeon, Records: []region.Record{box(10)}}
	g.namedRegions[shroudRegionTable] = &region.File{Tag: region.SubTagShroud, Records: []region.Record{box(2)}}
	g.updateShroud()
	assert.Assert(t, !s.levels[center].isProtected())
	assert.Equal(t, s.levels[center].darkness(), byte(14))
	assert.Assert(t, s.levels[center+4].isProtected())
	assert.Equal(t, s.levels[center+4].darkness(), byte(15))
	assert.Assert(t, !s.levels[center+8*shroudWidth].isProtected())
	assert.Equal(t, s.levels[center+8*shroudWidth].darkness(), byte(15))

	g.player.X += 20 * cellPx
	g.updateShroud()
	assert.Assert(t, !s.levels[center+4].isProtected())
	assert.Equal(t, s.levels[center+4].darkness(), byte(0))
	assert.Assert(t, s.levels[center+5].isProtected())
	assert.Equal(t, s.levels[center+5].darkness(), byte(15))
}
