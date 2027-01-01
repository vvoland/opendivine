// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"fmt"
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"grono.dev/opendivine/pkg/assets/assetid"
	"grono.dev/opendivine/pkg/assets/bmg"
)

type healingPanel struct {
	ui      *plateAssets
	yes, no plateButton
	panel   *ebiten.Image
	text    string
	width   int
	lines   []tipRow
}

func (p *healingPanel) loadButtons() error {
	for _, b := range []struct {
		id  int
		dst *plateButton
	}{{assetid.ConfirmButton, &p.yes}, {assetid.CancelButton, &p.no}} {
		if b.dst.normal != nil {
			continue
		}

		cell := func(state int) bmg.Cell { return bmg.Cell{List: assetid.Controls, Index: b.id + state} }

		button, err := p.ui.button(&bmg.Control{Normal: cell(assetid.ButtonNormal), Highlight: cell(assetid.ButtonHovered), Pressed: cell(assetid.ButtonPressed)})
		if err != nil {
			return fmt.Errorf("image list %d button %d: %w", assetid.Controls, b.id, err)
		}

		*b.dst = button
	}

	return nil
}

func (g *Game) healingLayout() ebiten.GeoM {
	h := &g.healing

	const padding = 12

	width := g.winW / int(uiScale(g.winW, g.winH))
	if h.panel == nil || h.text != h.message || h.width != width {
		h.text, h.width = h.message, width
		font := &g.bag.art.gold

		h.lines = h.lines[:0]
		for _, line := range font.wrap(h.message, max(1, width-4*padding)) {
			h.lines = append(h.lines, tipRow{text: line, font: font})
		}

		text := tipSize(h.lines, 1)
		yes, no := h.yes.normal.Bounds(), h.no.normal.Bounds()
		gap := max(yes.Dx(), no.Dx()) + padding
		w := max(text.X, 2*gap) + 2*padding
		y := text.Y + padding
		h.panel = ebiten.NewImage(w, y+max(yes.Dy(), no.Dy())+padding)

		x := w / 2
		if !h.notice {
			x -= gap / 2
		}

		h.yes.pos = image.Pt(x-yes.Dx()/2, y)
		h.no.pos = image.Pt(x+gap-no.Dx()/2, y)
		h.yes.area = yes.Add(h.yes.pos)
		h.no.area = no.Add(h.no.pos)
	}

	return platePlacement(g.winW, g.winH, h.panel, false)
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
	if g.healing.message == "" {
		return
	}

	m := g.healingLayout()
	m.Invert()
	x, y := m.Apply(float64(cursor.X), float64(cursor.Y))

	local := image.Pt(int(x), int(y))
	switch {
	case local.In(g.healing.yes.area):
		g.answerHealing(true)
	case !g.healing.notice && local.In(g.healing.no.area):
		g.answerHealing(false)
	}
}

func (g *Game) drawHealing(dst *ebiten.Image) {
	h := &g.healing
	m := g.healingLayout()
	mouse := plateCursor(m)

	h.panel.Clear()
	drawTipBox(h.panel, h.panel.Bounds(), h.lines, 1)
	h.yes.draw(h.panel, mouse, false)

	if !h.notice {
		h.no.draw(h.panel, mouse, false)
	}

	dst.DrawImage(h.panel, &ebiten.DrawImageOptions{GeoM: m})
}
