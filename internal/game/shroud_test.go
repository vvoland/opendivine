// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"image"
	"testing"

	"gotest.tools/v3/assert"

	"grono.dev/opendivine/internal/game/character"
)

func TestShroudCutawayWithoutRenderAction(t *testing.T) {
	t.Parallel()

	fog := newShroud()
	g := Game{shrouds: map[int]*shroud{0: fog}, cutaway: &exitScene{}}
	assert.Assert(t, g.visibleShroud() == fog)
}

func TestShroudSight14(t *testing.T) {
	t.Parallel()

	s := newShroud()
	s.reveal(20, 40, 14, fullDarkness)

	// At sight 14 the middle five rows reach 320 px on either side.
	// The three rows beyond each end narrow by one cell per side.
	widths := []int{0, 5, 7, 9, 11, 11, 11, 11, 11, 9, 7, 5, 0}
	for row, width := range widths {
		for dx := -6; dx <= 6; dx++ {
			want := byte(15)
			if width > 0 && dx >= -width/2 && dx <= width/2 {
				want = 0
			}

			i := (40+row-6)*shroudWidth + 20 + dx
			assert.Equal(t, s.levels[i].darkness(), want, "offset (%d, %d)", dx, row-6)
		}
	}
}

func TestShroudExploration(t *testing.T) {
	t.Parallel()

	g := Game{
		player:  &character.Character{},
		shrouds: map[int]*shroud{0: newShroud(), 1: newShroud()},
	}
	for range fullDarkness {
		g.updateShroud()
	}

	assert.Equal(t, g.shrouds[0].levels[0].darkness(), byte(0))

	// Panning the camera must not reveal the far corner. Walking there
	// while fog rendering is disabled must still reveal it gradually.
	g.camX, g.camY = worldXPx, worldYPx
	g.updateShroud()

	last := shroudWidth*shroudHeight - 1
	assert.Equal(t, g.shrouds[0].levels[last].darkness(), byte(15))

	g.hideShroud = true

	g.player.X, g.player.Y = worldXPx-1, worldYPx-1
	for tick := 1; tick <= 16; tick++ {
		g.updateShroud()
		assert.Equal(t, g.shrouds[0].levels[last].darkness(), byte(max(0, 15-tick)))
	}

	g.hideShroud = false
	g.region = 1
	g.updateShroud()
	assert.Equal(t, g.shrouds[1].levels[0].darkness(), byte(15))

	g.region = 0
	g.updateShroud()
	assert.Equal(t, g.shrouds[0].levels[0].darkness(), byte(0))
}

func TestShroudRendererMapSwitch(t *testing.T) {
	t.Parallel()

	var renderer shroudRenderer

	explored := &shroud{levels: make([]shroudCorner, shroudWidth*shroudHeight)}
	dark := newShroud()
	dark.levels[0] = dark.levels[0].hide()
	world := image.Rect(0, 0, shroudWidth, shroudHeight)

	area, pixels := renderer.takeUpload(explored)
	assert.Equal(t, area, world)
	assert.Equal(t, pixels[3], byte(0))

	area, pixels = renderer.takeUpload(dark)
	assert.Equal(t, area, world)
	assert.Equal(t, pixels[3], byte(255))

	area, pixels = renderer.takeUpload(explored)
	assert.Equal(t, area, world)
	assert.Equal(t, pixels[3], byte(0))
}

func TestShroudHover(t *testing.T) {
	t.Parallel()

	s := newShroud()
	g := Game{
		shrouds: map[int]*shroud{0: s},
		insts:   []objectInst{{SpriteW: cellPx, SpriteH: cellPx}},
	}
	assert.Equal(t, g.hoverObjectAt(32, 32), -1)

	g.hideShroud = true
	assert.Equal(t, g.hoverObjectAt(32, 32), 0)

	// A fading far corner affects the center but not the left edge.
	g.hideShroud = false
	s.levels[shroudWidth+1] = fullDarkness - 1

	assert.Equal(t, g.hoverObjectAt(32, 32), 0)
	assert.Equal(t, g.hoverObjectAt(0, 32), -1)
	g.zoom, g.showObjects, g.insts[0].Interactive = 1, true, true
	assert.Equal(t, g.worldTargetAt(0, 32), -1)
	assert.Equal(t, g.worldTargetAt(32, 32), 0)
	g.journal.open = true
	assert.Equal(t, g.worldTargetAt(32, 32), -1)
}
