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
	images         map[int]*ebiten.Image
	portraitBank   *cpacked.Reader
	portraits      map[int]*ebiten.Image
	panel          *ebiten.Image
	white, yellow  plateFont
	scroll         int
	history        []string
	readingHistory bool
}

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

func (p *dialogPlate) load(dir string) error {
	images, err := creatorImages(dir, 8, 3, 241, 242, 243, 244, 245, 246, 247, 252, 253, 254, 255, 256, 285, 286, 287, 297, 298, 299)
	if err != nil {
		return err
	}

	p.images = images

	p.portraitBank, err = openImagelist(dir, assetid.PortraitsAndSkills)
	if err != nil {
		return err
	}

	p.portraits = make(map[int]*ebiten.Image)

	p.panel = ebiten.NewImageWithOptions(images[3].Bounds(), nil)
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
	text  string
	reply int // one-based, zero for speech
}

const dialogRows = 10

func (g *Game) dialogText() (string, []dialogRow) {
	c := &g.talk

	var rows []dialogRow

	add := func(text string, reply int) {
		for _, s := range c.plate.white.wrap(text, 440) {
			rows = append(rows, dialogRow{s, reply})
		}
	}

	if g.cutaway != nil && g.cutaway.playing != nil {
		p := g.cutaway.playing
		add(p.lines[0].Text, 0)

		return p.speaker, rows
	}

	if c.plate.readingHistory {
		for _, line := range c.plate.history {
			add(line, 0)
		}

		add(c.speaker+": "+c.Answer().Text, 0)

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

func (p *dialogPlate) replyAt(rows []dialogRow, mouse image.Point) int {
	if !mouse.In(image.Rect(94, 44, 536, 44+16*dialogRows)) {
		return 0
	}

	i := p.scroll + (mouse.Y-44)/16
	if i >= len(rows) {
		return 0
	}

	return rows[i].reply
}

var dialogAction = image.Rect(17, 179, 77, 212)
var dialogHistory = image.Rect(17, 136, 77, 169)
var dialogUp = image.Rect(547, 16, 566, 42)
var dialogDown = image.Rect(547, 188, 566, 214)

func (g *Game) closeDialog() {
	p := &g.talk.plate
	if p.readingHistory {
		p.readingHistory = false
		p.scroll = 0

		return
	}

	if !g.talk.closeDisabled {
		g.talk.Close()
	}
}

func (g *Game) clickDialogButton(mouse image.Point, rows int) bool {
	p := &g.talk.plate

	monologue := g.cutaway != nil && g.cutaway.playing != nil
	switch {
	case mouse.In(dialogUp) && p.scroll > 0:
		g.clickPlateButton(285)

		p.scroll--
	case mouse.In(dialogDown) && p.scroll+dialogRows < rows:
		g.clickPlateButton(297)

		p.scroll++
	case mouse.In(dialogAction) && monologue:
		g.clickPlateButton(254)
		g.cutaway.playing.remaining = 0
	case mouse.In(dialogAction) && (p.readingHistory || !g.talk.closeDisabled):
		g.clickPlateButton(241)
		g.closeDialog()
	case mouse.In(dialogHistory) && !monologue:
		g.clickPlateButton(245)

		p.readingHistory = !p.readingHistory
		p.scroll = 0
	default:
		return false
	}

	return true
}

func (g *Game) updateDialog() {
	p := &g.talk.plate
	_, rows := g.dialogText()

	mouse := plateCursor(platePlacement(g.winW, g.winH, p.panel, true))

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

	p.scroll = max(0, min(p.scroll, len(rows)-dialogRows))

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
		if (i < 9 && inpututil.IsKeyJustPressed(ebiten.Key1+ebiten.Key(i))) || (click && p.replyAt(rows, mouse) == i+1) {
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

	name := g.cfg.HeroName
	if name == "" {
		name = ">"
	} else {
		name += ":"
	}

	c.plate.history = append(c.plate.history, c.speaker+": "+c.Answer().Text, name+" "+c.Reply(i).Text, "")
	c.Choose(i)
}

func (g *Game) drawDialog(screen *ebiten.Image) {
	p := &g.talk.plate

	speaker, rows := g.dialogText()

	m := platePlacement(g.winW, g.winH, p.panel, true)
	mouse := plateCursor(m)
	dst := p.panel
	dst.Clear()
	blit(dst, p.images[3], 0, 0)

	button := func(id int, box image.Rectangle) {
		if mouse.In(box) {
			if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
				id++
			} else {
				id += 2
			}
		}

		blit(dst, p.images[id], box.Min.X, box.Min.Y)
	}

	if g.cutaway != nil && g.cutaway.playing != nil {
		blit(dst, p.images[253], 7, 80)
		button(254, dialogAction)
	} else {
		blit(dst, p.images[252], 17, 93)

		if p.readingHistory {
			blit(dst, p.images[246], dialogHistory.Min.X, dialogHistory.Min.Y)
		} else {
			button(245, dialogHistory)
		}

		if g.talk.closeDisabled && !p.readingHistory {
			blit(dst, p.images[244], dialogAction.Min.X, dialogAction.Min.Y)
		} else {
			button(241, dialogAction)
		}
	}

	if portrait := g.dialogPortrait(speaker); portrait != nil {
		// Face the text and center both 57×57 and 59×59 portraits.
		size := portrait.Bounds().Size()
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Scale(-1, 1)
		op.GeoM.Translate(float64(17+(59-size.X)/2+size.X), float64(17+(59-size.Y)/2))
		dst.DrawImage(portrait, op)
	}

	p.yellow.left(dst, 95, 24, speaker)

	if p.scroll > 0 {
		button(285, dialogUp)
	}

	if len(rows) > p.scroll+dialogRows {
		button(297, dialogDown)
	}

	hover := p.replyAt(rows, mouse)
	for i, row := range rows[p.scroll:min(len(rows), p.scroll+dialogRows)] {
		font := &p.white
		if row.reply != 0 && row.reply == hover {
			font = &p.yellow
		}

		font.left(dst, 95, 46+16*i, row.text)
	}

	screen.DrawImage(dst, &ebiten.DrawImageOptions{GeoM: m})
}
