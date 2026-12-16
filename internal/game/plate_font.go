// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"os"

	"github.com/hajimehoshi/ebiten/v2"
	"grono.dev/opendivine/pkg/assets/cpacked"
)

type plateFont struct {
	glyphs [128]cpacked.Glyph
	images [128]*ebiten.Image
}

func (f *plateFont) load(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	f.glyphs, err = cpacked.DecodeFont(data)
	if err != nil {
		return err
	}

	for ch, glyph := range f.glyphs {
		if glyph.Cell != nil {
			f.images[ch] = ebitenImageFromObject(glyph.Cell)
		}
	}

	f.glyphs[' '].Advance = f.glyphs['i'].Advance

	return nil
}

func blit(dst, src *ebiten.Image, x, y int) {
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(x), float64(y))
	dst.DrawImage(src, op)
}

func (f *plateFont) width(text string) int {
	width := 0

	for _, ch := range text {
		if ch < 128 {
			width += f.glyphs[ch].Advance
		}
	}

	return width
}

func (f *plateFont) left(dst *ebiten.Image, x, y int, text string) {
	for _, ch := range text {
		if ch >= 128 {
			continue
		}

		glyph := f.glyphs[ch]
		if im := f.images[ch]; im != nil {
			blit(dst, im, x+glyph.X, y-glyph.Y)
		}

		x += glyph.Advance
	}
}
