// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	_ "embed"
	"image"

	"github.com/hajimehoshi/ebiten/v2"
)

//go:embed shroud.kage
var shroudSource []byte

type shroudRenderer struct {
	shader *ebiten.Shader
	mask   *ebiten.Image
	active *shroud
}

func newShroudRenderer() (*shroudRenderer, error) {
	shader, err := ebiten.NewShader(shroudSource)
	if err != nil {
		return nil, err
	}

	return &shroudRenderer{shader: shader, mask: ebiten.NewImage(shroudWidth, shroudHeight)}, nil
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

	// Each shader unit spans a full tile, starting at its top-left corner.
	op := &ebiten.DrawRectShaderOptions{}
	op.Images[0] = r.mask
	op.GeoM.Scale(cellPx*zoom, cellPx*zoom)
	op.GeoM.Translate(originX, originY)
	screen.DrawRectShader(shroudWidth, shroudHeight, r.shader, op)
}
