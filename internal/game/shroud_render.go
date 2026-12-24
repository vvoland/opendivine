// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
)

type shroudRenderer struct {
	mask   *ebiten.Image
	active *shroud
}

func newShroudRenderer() *shroudRenderer {
	return &shroudRenderer{mask: ebiten.NewImage(shroudWidth, shroudHeight)}
}

// All maps share one texture. Switching maps replaces the entire mask, even
// when the destination map hasn't changed since it was last drawn.
func (r *shroudRenderer) takeUpload(s *shroud) (image.Rectangle, []byte) {
	area := s.dirty
	if r.active != s {
		area = image.Rect(0, 0, shroudWidth, shroudHeight)
		r.active = s
	}

	if area.Empty() {
		return image.Rectangle{}, nil
	}

	pixels := make([]byte, area.Dx()*area.Dy()*4)
	for y := area.Min.Y; y < area.Max.Y; y++ {
		for x := area.Min.X; x < area.Max.X; x++ {
			i := (y-area.Min.Y)*area.Dx() + x - area.Min.X
			pixels[4*i+3] = s.levels[y*shroudWidth+x].darkness() * (255 / fullDarkness)
		}
	}

	s.dirty = image.Rectangle{}

	return area, pixels
}

func (r *shroudRenderer) draw(screen *ebiten.Image, s *shroud, zoom, originX, originY float64) {
	if area, pixels := r.takeUpload(s); !area.Empty() {
		r.mask.SubImage(area).(*ebiten.Image).WritePixels(pixels)
	}

	// Align texel centers with world corners and interpolate between them.
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Translate(-0.5, -0.5)
	op.GeoM.Scale(cellPx*zoom, cellPx*zoom)
	op.GeoM.Translate(originX, originY)
	screen.DrawImage(r.mask, op)
}
