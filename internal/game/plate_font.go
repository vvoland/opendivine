// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"fmt"
	"os"

	"github.com/hajimehoshi/ebiten/v2"
	"grono.dev/opendivine/pkg/assets/cpacked"
)

type plateFont struct {
	glyphs [256]cpacked.Glyph
	images [256]*ebiten.Image
}

func (f *plateFont) load(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	f.glyphs, err = cpacked.DecodeFont(data)
	if err != nil {
		return fmt.Errorf("decode font %q: %w", path, err)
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

func (f *plateFont) character(ch rune) rune {
	if ch >= 128 && (ch >= rune(len(f.glyphs)) || f.glyphs[ch].Advance == 0) {
		return '?'
	}

	return ch
}

func (f *plateFont) width(text string) int {
	width := 0

	for _, ch := range text {
		width += f.glyphs[f.character(ch)].Advance
	}

	return width
}

func (f *plateFont) left(dst *ebiten.Image, x, y int, text string) {
	f.leftScaled(dst, float64(x), float64(y), 1, text)
}

func (f *plateFont) leftScaled(dst *ebiten.Image, x, y, scale float64, text string) {
	for _, ch := range text {
		ch = f.character(ch)

		glyph := f.glyphs[ch]
		if im := f.images[ch]; im != nil {
			op := &ebiten.DrawImageOptions{}
			op.GeoM.Scale(scale, scale)
			op.GeoM.Translate(x+float64(glyph.X)*scale, y-float64(glyph.Y)*scale)
			dst.DrawImage(im, op)
		}

		x += float64(glyph.Advance) * scale
	}
}
