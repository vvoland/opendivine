// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"image"
	"math"
)

const (
	shroudWidth  = worldCellsX + 1
	shroudHeight = worldCellsY + 1
	fullDarkness = 15
)

type shroudCorner byte

func (c shroudCorner) darkness() byte { return byte(c) }

func (c shroudCorner) reveal(step byte) shroudCorner {
	return c - shroudCorner(min(step, c.darkness()))
}

// Each map remembers darkness at the corners of its 64-pixel cells.
type shroud struct {
	levels []shroudCorner
	dirty  image.Rectangle
}

func newShroud() *shroud {
	s := &shroud{levels: make([]shroudCorner, shroudWidth*shroudHeight)}
	for i := range s.levels {
		s.levels[i] = fullDarkness
	}

	return s
}

// The octagon has full-width middle rows and tapers one cell per row
// beyond them. Both divisions truncate independently (re_docs/formats/shroud.md).
func (s *shroud) reveal(cx, cy, sight int, step byte) {
	flat := sight / 6
	radius := sight/2 - flat
	changed := false

	for y := max(0, cy-radius); y <= min(shroudHeight-1, cy+radius); y++ {
		half := radius - max(0, y-cy-flat, cy-y-flat)
		for x := max(0, cx-half); x <= min(shroudWidth-1, cx+half); x++ {
			i := y*shroudWidth + x

			if next := s.levels[i].reveal(step); next != s.levels[i] {
				s.levels[i] = next
				changed = true
			}
		}
	}

	if changed {
		area := image.Rect(cx-radius, cy-radius, cx+radius+1, cy+radius+1)
		s.dirty = s.dirty.Union(area.Intersect(image.Rect(0, 0, shroudWidth, shroudHeight)))
	}
}

func (s *shroud) opaqueAt(wx, wy float64) bool {
	if !(wx >= 0 && wx < worldXPx && wy >= 0 && wy < worldYPx) {
		return false
	}

	// The fog is opaque only if all contributing corners are dark.
	// On a grid line only the corners on that line contribute.
	cx, cy := wx/cellPx, wy/cellPx

	x1, y1 := int(math.Ceil(cx)), int(math.Ceil(cy))
	for y := int(cy); y <= y1; y++ {
		for x := int(cx); x <= x1; x++ {
			if s.levels[y*shroudWidth+x].darkness() != fullDarkness {
				return false
			}
		}
	}

	return true
}
