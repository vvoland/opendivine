// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"fmt"
	"image"
	"log"
	"math"
	"os"
	"path/filepath"
)

const (
	shroudWidth  = worldCellsX + 1
	shroudHeight = worldCellsY + 1
	fullDarkness = 15
)

type shroudCorner byte

const (
	darknessMask shroudCorner = 0x0f
	protected    shroudCorner = 0x10 // local sight cannot clear this corner
	wasDark      shroudCorner = 0x20
	wasProtected shroudCorner = 0x40
	masked       shroudCorner = 0x80 // temporarily hidden by the current region
)

func (c shroudCorner) darkness() byte { return byte(c & darknessMask) }

func (c shroudCorner) isProtected() bool { return c&protected != 0 }

func (c shroudCorner) reveal(step byte) shroudCorner {
	if c.isProtected() {
		return c
	}

	return c - shroudCorner(min(step, c.darkness()))
}

func (c shroudCorner) snapshot() shroudCorner {
	c &= protected | darknessMask
	if c.isProtected() {
		c |= wasProtected
	}

	if c.darkness() != 0 {
		c |= wasDark
	}

	return c
}

func (c shroudCorner) allowReveal() shroudCorner {
	return c.snapshot() &^ protected
}

func (c shroudCorner) hide() shroudCorner {
	return c.snapshot() | masked | protected | fullDarkness
}

// The engine saves darkness as one bit, so a partially explored corner
// returns to full darkness.
func (c shroudCorner) restore() shroudCorner {
	if c&masked == 0 {
		return c
	}

	var restored shroudCorner
	if c&wasDark != 0 {
		restored = fullDarkness
	}

	if c&wasProtected != 0 {
		restored |= protected
	}

	return restored
}

// Each map remembers darkness at the corners of its 64-pixel cells.
type shroud struct {
	levels []shroudCorner
	dirty  image.Rectangle
	region shroudRegion
}

func newShroud() *shroud {
	s := &shroud{levels: make([]shroudCorner, shroudWidth*shroudHeight)}
	for i := range s.levels {
		s.levels[i] = fullDarkness
	}

	return s
}

func loadShroud(dir string, world int) *shroud {
	path := filepath.Join(dir, "main", "startup", fmt.Sprintf("shroud.x%d", world))

	data, err := os.ReadFile(path)
	if err == nil && (len(data) != 1+shroudWidth*shroudHeight || data[0] > 1) {
		err = fmt.Errorf("invalid shroud header or length in %s", path)
	}

	if err != nil {
		log.Printf("shroud: %v (using unexplored map)", err)

		return newShroud()
	}

	s := &shroud{levels: make([]shroudCorner, shroudWidth*shroudHeight)}
	for i, v := range data[1:] {
		s.levels[i] = shroudCorner(v)
	}

	if data[0] != 0 {
		// The file records that a mask was active but not which one.
		s.restore(restoreBounds)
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

	// The fan is opaque only if all contributing corners are dark.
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
