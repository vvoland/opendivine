// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"fmt"
	"image"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"grono.dev/opendivine/pkg/assets/assetid"
	"grono.dev/opendivine/pkg/assets/cpacked"
)

// DualDialog and Monologue share the frame and scroll track in dialogpl.bmg.
type dialogPlate struct {
	dual, log, mono dialogForm
	portraitBank    *cpacked.Reader
	portraits       map[int]*ebiten.Image
	panel           *ebiten.Image
	white, yellow   plateFont
	scroll          int
	history         []dialogTurn
	readingHistory  bool
	replyScroll     int
	drag            scrollDrag
}

type dialogTurn struct {
	answer, reply string
}

type dialogForm struct {
	back, cover, action, history, trade plateButton
	portrait                            image.Point
	scrollControl
}

func (g *Game) dialogForm() *dialogForm {
	p := &g.talk.plate
	if g.cutaway != nil && g.cutaway.playing != nil {
		return &p.mono
	}

	if p.readingHistory {
		return &p.log
	}

	return &p.dual
}

const dialogLineHeight = 16

func (f *dialogForm) rows() int { return max(1, f.content.Dy()/dialogLineHeight-1) }

func (g *Game) dialogPortrait(speaker string) *ebiten.Image {
	p := &g.talk.plate

	n := g.sceneActor(speaker)
	if n == nil {
		return nil
	}

	id := n.data.Portrait
	if portrait, ok := p.portraits[id]; ok {
		return portrait
	}

	var portrait *ebiten.Image
	if cell, err := p.portraitBank.DecodeCell(id); err == nil {
		portrait = ebitenImageFromObject(cell)
	}

	p.portraits[id] = portrait

	return portrait
}

func (p *dialogPlate) load(dir string, ui *plateAssets) error {
	var err error

	for name, f := range map[string]*dialogForm{"DualDialog": &p.dual, "DialogLog": &p.log, "Monologue": &p.mono} {
		form := ui.forms["dialogpl"][name]
		if err := f.scrollControl.load(ui, form.Child("subwindow", -1)); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}

		for _, c := range form.Children {
			switch c.Kind {
			case "custom":
				f.portrait = c.Pos
			case "button":
				b, err := ui.button(c)
				if err != nil {
					return err
				}

				switch {
				case c.ID < 0 && f.back.normal == nil:
					f.back = b
				case c.ID < 0:
					f.cover = b
				case f == &p.dual && c.ID == 0:
					f.trade = b
				case f == &p.dual && c.ID == 1:
					f.history = b
				case f == &p.dual && c.ID == 2, f == &p.log && c.ID == 99, f == &p.mono && c.ID == 0:
					f.action = b
				}
			}
		}

		if f.back.normal == nil || f.action.normal == nil || f != &p.dual && f.cover.normal == nil || f == &p.dual && (f.trade.disabled == nil || f.action.disabled == nil || f.history.normal == nil) {
			return fmt.Errorf("incomplete %s form", name)
		}
	}

	p.portraitBank, err = openImagelist(dir, assetid.PortraitsAndSkills)
	if err != nil {
		return err
	}

	p.portraits = make(map[int]*ebiten.Image)

	p.panel = ebiten.NewImageWithOptions(p.dual.back.normal.Bounds(), nil)
	if err := p.white.load(dir + "/fonts/dialog_white.fnt"); err != nil {
		return err
	}

	return p.yellow.load(dir + "/fonts/dialog_yellow.fnt")
}

// Keep the controls in native plate coordinates even on small windows.
func platePlacement(w, h int, panel *ebiten.Image, bottom bool) ebiten.GeoM {
	size := panel.Bounds().Size()
	scale := uiScale(w, h)

	x, y := float64(w)-float64(size.X)*scale, float64(h)-float64(size.Y)*scale
	if bottom {
		y = max(0, y-12*scale)
	} else {
		y /= 2
	}

	var m ebiten.GeoM
	m.Scale(scale, scale)
	m.Translate(math.Floor(x/2), math.Floor(y))

	return m
}

func plateCursor(m ebiten.GeoM) image.Point {
	if !m.IsInvertible() {
		return image.Pt(-1, -1)
	}

	m.Invert()

	x, y := ebiten.CursorPosition()
	px, py := m.Apply(float64(x), float64(y))

	return image.Pt(int(math.Floor(px)), int(math.Floor(py)))
}

func (f *plateFont) wrap(text string, width int) []string {
	var lines []string

	for paragraph := range strings.SplitSeq(text, "\n") {
		var line strings.Builder

		used := 0
		for word := range strings.FieldsSeq(paragraph) {
			if used > 0 && used+f.glyphs[' '].Advance+f.width(word) > width {
				lines = append(lines, line.String())
				line.Reset()

				used = 0
			}

			if used > 0 {
				line.WriteByte(' ')

				used += f.glyphs[' '].Advance
			}

			for _, ch := range word {
				ch = f.character(ch)

				if used > 0 && used+f.glyphs[ch].Advance > width {
					lines = append(lines, line.String())
					line.Reset()

					used = 0
				}

				line.WriteRune(ch)
				used += f.glyphs[ch].Advance
			}
		}

		lines = append(lines, line.String())
	}

	return lines
}

type dialogRow struct {
	text   string
	reply  int // one-based, zero for speech
	yellow bool
}

func (g *Game) dialogText() (string, []dialogRow) {
	c := &g.talk

	var rows []dialogRow

	width := g.dialogForm().content.Dx()

	add := func(text string, reply int) {
		for _, s := range c.plate.white.wrap(text, width) {
			rows = append(rows, dialogRow{text: s, reply: reply})
		}
	}

	if g.cutaway != nil && g.cutaway.playing != nil {
		p := g.cutaway.playing
		add(p.lines[0].Text, 0)

		return p.speaker, rows
	}

	if c.plate.readingHistory {
		answer := func(text string) {
			for _, s := range c.plate.yellow.wrap(text, width) {
				rows = append(rows, dialogRow{text: s, yellow: true})
			}
		}
		for _, turn := range c.plate.history {
			answer(turn.answer)

			rows = append(rows, dialogRow{})

			add(turn.reply, 0)

			rows = append(rows, dialogRow{})
		}

		answer(c.Answer().Text)

		return c.speaker, rows
	}

	add(c.Answer().Text, 0)

	rows = append(rows, dialogRow{})

	if c.ReplyCount() == 0 {
		add("1. [Esc]", 1)
	}

	for i := range c.ReplyCount() {
		add(fmt.Sprintf("%d. %s", i+1, c.Reply(i).Text), i+1)
	}

	return c.speaker, rows
}

func (f *dialogForm) replyAt(rows []dialogRow, mouse image.Point, scroll int) int {
	if !mouse.In(f.content) || mouse.Y < f.content.Min.Y+dialogLineHeight {
		return 0
	}

	line := (mouse.Y-f.content.Min.Y)/dialogLineHeight - 1

	i := scroll + line
	if line >= f.rows() || i >= len(rows) {
		return 0
	}

	return rows[i].reply
}

func (g *Game) closeDialog() {
	p := &g.talk.plate
	if p.readingHistory {
		p.readingHistory = false
		p.scroll = p.replyScroll

		return
	}

	if !g.talk.closeDisabled {
		g.talk.Close()
	}
}

func (g *Game) clickDialogButton(mouse image.Point, rows int) bool {
	p := &g.talk.plate

	monologue := g.cutaway != nil && g.cutaway.playing != nil

	f := g.dialogForm()
	switch {
	case mouse.In(f.track) && rows > f.rows():
		bar := f.bar(rows, f.rows(), p.scroll)
		if !p.drag.start(bar, mouse) {
			p.scroll = bar.position(mouse.Y - bar.thumb.Dy()/2)
		}
	case mouse.In(f.up.area) && p.scroll > 0:
		g.clickPlateButton(f.up)

		p.scroll--
	case mouse.In(f.down.area) && p.scroll+f.rows() < rows:
		g.clickPlateButton(f.down)

		p.scroll++
	case mouse.In(f.action.area) && monologue:
		g.clickPlateButton(f.action)
		g.cutaway.playing.remaining = 0
	case mouse.In(f.action.area) && (p.readingHistory || !g.talk.closeDisabled):
		g.clickPlateButton(f.action)
		g.closeDialog()
	case mouse.In(f.history.area):
		g.clickPlateButton(f.history)

		p.readingHistory = true
		p.replyScroll = p.scroll
		p.scroll = 0
	default:
		return false
	}

	return true
}

func (g *Game) updateDialog() {
	p := &g.talk.plate
	f := g.dialogForm()
	_, rows := g.dialogText()

	mouse := plateCursor(platePlacement(g.winW, g.winH, p.panel, true))
	if p.drag.active {
		if !ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) || !ebiten.IsFocused() {
			p.drag.active = false
			return
		}

		bar := f.bar(len(rows), f.rows(), p.scroll)
		p.scroll = bar.position(mouse.Y - p.drag.offset)

		return
	}

	click := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)
	if click && g.clickDialogButton(mouse, len(rows)) {
		return
	}

	_, wheel := ebiten.Wheel()
	switch {
	case wheel > 0 || inpututil.IsKeyJustPressed(ebiten.KeyUp):
		p.scroll--
	case wheel < 0 || inpututil.IsKeyJustPressed(ebiten.KeyDown):
		p.scroll++
	}

	p.scroll = max(0, min(p.scroll, len(rows)-f.rows()))

	if g.cutaway != nil && g.cutaway.playing != nil {
		if inpututil.IsKeyJustPressed(ebiten.KeySpace) || inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
			g.cutaway.playing.remaining = 0
		}

		return
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		g.closeDialog()
		return
	}

	if p.readingHistory {
		return
	}

	for i := range max(1, g.talk.ReplyCount()) {
		if (i < 9 && inpututil.IsKeyJustPressed(ebiten.Key1+ebiten.Key(i))) || (click && f.replyAt(rows, mouse, p.scroll) == i+1) {
			p.scroll = 0

			if g.talk.ReplyCount() == 0 {
				g.talk.Close()
			} else {
				g.chooseReply(i)
			}

			return
		}
	}
}

func (g *Game) chooseReply(i int) {
	c := &g.talk
	c.plate.history = append(c.plate.history, dialogTurn{answer: c.Answer().Text, reply: c.Reply(i).Text})
	c.Choose(i)
}

func (g *Game) drawDialog(screen *ebiten.Image) {
	p := &g.talk.plate
	f := g.dialogForm()
	speaker, rows := g.dialogText()
	m := platePlacement(g.winW, g.winH, p.panel, true)
	mouse := plateCursor(m)
	dst := p.panel
	dst.Clear()
	f.back.draw(dst, mouse, false)

	var tip string

	button := func(b plateButton) {
		b.draw(dst, mouse, false)

		if mouse.In(b.area) {
			tip = g.hud.labels[b.tip]
		}
	}
	heading := speaker

	if f == &p.dual {
		blit(dst, f.trade.disabled, f.trade.pos.X, f.trade.pos.Y)
		button(f.history)
	} else {
		f.cover.draw(dst, mouse, false)

		if f == &p.log {
			heading = g.hud.labels[655] + " " + speaker
		}
	}

	if f == &p.dual && g.talk.closeDisabled {
		blit(dst, f.action.disabled, f.action.pos.X, f.action.pos.Y)
	} else {
		button(f.action)
	}

	if portrait := g.dialogPortrait(speaker); portrait != nil {
		// Face the text and center both 57×57 and 59×59 portraits.
		size := portrait.Bounds().Size()
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Scale(-1, 1)
		op.GeoM.Translate(float64(f.portrait.X+(59-size.X)/2+size.X), float64(f.portrait.Y+(59-size.Y)/2))
		dst.DrawImage(portrait, op)
	}

	x, y := f.content.Min.X, f.content.Min.Y
	p.yellow.left(dst, x, y, heading)
	bar := f.bar(len(rows), f.rows(), p.scroll)
	bar.draw(dst, mouse, p.drag.active)

	hover := f.replyAt(rows, mouse, p.scroll)
	for i, row := range rows[p.scroll:min(len(rows), p.scroll+f.rows())] {
		font := &p.white
		if row.yellow || row.reply != 0 && row.reply == hover {
			font = &p.yellow
		}

		font.left(dst, x, y+(i+1)*dialogLineHeight, row.text)
	}

	screen.DrawImage(dst, &ebiten.DrawImageOptions{GeoM: m})
	g.drawUITip(screen, tip)
}
