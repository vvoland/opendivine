// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"grono.dev/opendivine/pkg/assets/assetid"
)

func (h *healingService) controls(w, hgt int) (yes, no image.Rectangle) {
	x, y := w/2, hgt/2+18
	if !h.notice {
		x -= 32
	}

	yes = h.buttons[assetid.ConfirmButton].Bounds()
	yes = yes.Add(image.Pt(x-yes.Dx()/2, y-yes.Dy()/2))

	if !h.notice {
		no = h.buttons[assetid.CancelButton].Bounds()
		no = no.Add(image.Pt(x+64-no.Dx()/2, y-no.Dy()/2))
	}

	return yes, no
}

func (g *Game) updateHealing() {
	switch {
	case inpututil.IsKeyJustPressed(ebiten.KeyEscape):
		g.answerHealing(false)
	case inpututil.IsKeyJustPressed(ebiten.KeyEnter):
		g.answerHealing(true)
	case inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft):
		g.clickHealing(image.Pt(ebiten.CursorPosition()))
	}
}

func (g *Game) clickHealing(cursor image.Point) {
	yes, no := g.healing.controls(g.winW, g.winH)
	switch {
	case cursor.In(yes):
		g.answerHealing(true)
	case cursor.In(no):
		g.answerHealing(false)
	}
}

func (g *Game) drawHealing(dst *ebiten.Image) {
	h := &g.healing
	w, height := dst.Bounds().Dx(), dst.Bounds().Dy()
	yes, no := h.controls(w, height)
	font := &g.bag.art.gold
	width := max(250, font.width(h.message)+32)
	left, top := (w-width)/2, height/2-48
	vector.FillRect(dst, float32(left), float32(top), float32(width), 96, color.NRGBA{18, 16, 13, 255}, false)
	vector.StrokeRect(dst, float32(left), float32(top), float32(width), 96, 2, color.NRGBA{183, 142, 78, 255}, false)
	font.left(dst, left+16, top+29, h.message)
	blit(dst, h.buttons[assetid.ConfirmButton], yes.Min.X, yes.Min.Y)

	if !no.Empty() {
		blit(dst, h.buttons[assetid.CancelButton], no.Min.X, no.Min.Y)
	}
}
