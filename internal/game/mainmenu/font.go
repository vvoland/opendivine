// SPDX-License-Identifier: GPL-3.0-only

package mainmenu

import (
	"image"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"

	"grono.dev/opendivine/assets"
)

var uncial *menuFont

func init() {
	f, err := opentype.Parse(assets.UncialAntiquaTTF)
	if err != nil {
		log.Fatalf("mainmenu: parsing embedded font: %v", err)
	}

	uncial = newMenuFont(f)
}

type menuFont struct {
	source *sfnt.Font
	faces  map[int]font.Face
	images map[textKey]*ebiten.Image
}

func newMenuFont(source *sfnt.Font) *menuFont {
	return &menuFont{source: source, faces: make(map[int]font.Face), images: make(map[textKey]*ebiten.Image)}
}

type textKey struct {
	px int
	s  string
}

func (m *menuFont) faceAt(px int) font.Face {
	if px < 1 {
		px = 1
	}

	if f, ok := m.faces[px]; ok {
		return f
	}

	f, err := opentype.NewFace(m.source, &opentype.FaceOptions{
		Size:    float64(px),
		DPI:     72, // 72 DPI => Size is in pixels
		Hinting: font.HintingFull,
	})
	if err != nil {
		log.Fatalf("mainmenu: building font face: %v", err)
	}

	m.faces[px] = f

	return f
}

// textImage rasterises s in white on a transparent background at the
// given pixel height, cached. White lets drawTinted recolour it.
func (f *menuFont) textImage(s string, px int) *ebiten.Image {
	key := textKey{px, s}
	if img, ok := f.images[key]; ok {
		return img
	}

	face := f.faceAt(px)
	m := face.Metrics()
	w := font.MeasureString(face, s).Ceil()
	h := (m.Ascent + m.Descent).Ceil()

	if w < 1 {
		w = 1
	}

	if h < 1 {
		h = 1
	}

	rgba := image.NewRGBA(image.Rect(0, 0, w, h))
	d := font.Drawer{
		Dst:  rgba,
		Src:  image.White,
		Face: face,
		Dot:  fixed.Point26_6{X: 0, Y: m.Ascent},
	}
	d.DrawString(s)

	img := ebiten.NewImageFromImage(rgba)
	f.images[key] = img

	return img
}
