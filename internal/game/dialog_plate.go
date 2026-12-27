// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"fmt"
	"image"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// DualDialog and Monologue share the frame and scroll track in dialogpl.bmg.
type dialogPlate struct {
	images        map[int]*ebiten.Image
	panel         *ebiten.Image
	white, yellow plateFont
	scroll        int
}

func (p *dialogPlate) load(dir string) error {
	images, err := creatorImages(dir, 8, 3, 241, 242, 243, 248, 252, 253, 254, 255, 256, 285, 286, 287, 297, 298, 299)
	if err != nil {
		return err
	}

	p.images = images

	p.panel = ebiten.NewImageWithOptions(images[3].Bounds(), nil)
	if err := p.white.load(dir + "/fonts/dialog_white.fnt"); err != nil {
		return err
	}

	return p.yellow.load(dir + "/fonts/dialog_yellow.fnt")
}

// Keep the controls in native plate coordinates even on small windows.
func platePlacement(w, h int, panel *ebiten.Image, bottom bool) ebiten.GeoM {
	size := panel.Bounds().Size()
	scale := min(1.0, float64(w)/float64(size.X), float64(h)/float64(size.Y))

	x, y := float64(w)-float64(size.X)*scale, float64(h)-float64(size.Y)*scale
	if bottom {
		y = max(0, y-12)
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
				if ch >= 128 {
					continue
				}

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

	add(c.Answer().Text, 0)

	rows = append(rows, dialogRow{})

	if c.ReplyCount() == 0 {
		add("1. Leave", 1)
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
var dialogUp = image.Rect(547, 16, 566, 42)
var dialogDown = image.Rect(547, 188, 566, 214)

func (g *Game) updateDialog() {
	p := &g.talk.plate
	_, rows := g.dialogText()
	mouse := plateCursor(platePlacement(g.winW, g.winH, p.panel, true))
	click := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)

	_, wheel := ebiten.Wheel()
	switch {
	case wheel > 0 || inpututil.IsKeyJustPressed(ebiten.KeyUp) || click && mouse.In(dialogUp):
		p.scroll--
	case wheel < 0 || inpututil.IsKeyJustPressed(ebiten.KeyDown) || click && mouse.In(dialogDown):
		p.scroll++
	}

	p.scroll = max(0, min(p.scroll, len(rows)-dialogRows))

	action := click && mouse.In(dialogAction)
	if g.cutaway != nil {
		if action || inpututil.IsKeyJustPressed(ebiten.KeySpace) || inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
			g.cutaway.playing.remaining = 0
		}

		return
	}

	if action || inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		g.talk.Close()
		return
	}

	for i := range max(1, g.talk.ReplyCount()) {
		if (i < 9 && inpututil.IsKeyJustPressed(ebiten.Key1+ebiten.Key(i))) || (click && p.replyAt(rows, mouse) == i+1) {
			p.scroll = 0

			if g.talk.ReplyCount() == 0 {
				g.talk.Close()
			} else {
				g.talk.Choose(i)
			}

			return
		}
	}
}

func (g *Game) drawDialog(screen *ebiten.Image) {
	p := &g.talk.plate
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

	if g.cutaway != nil {
		blit(dst, p.images[253], 7, 80)
		button(254, dialogAction)
	} else {
		// Disabled trade and history controls until their actions are available.
		blit(dst, p.images[252], 17, 93)
		blit(dst, p.images[248], 17, 136)
		button(241, dialogAction)
	}

	speaker, rows := g.dialogText()
	if n := g.sceneActor(speaker); n != nil && n.actor.StandingSprite != nil {
		sprite := n.actor.StandingSprite
		w := sprite.Bounds().Dx()
		face := sprite.Bounds().Intersect(image.Rect(w/2-28, 0, w/2+28, 56))
		blit(dst, sprite.SubImage(face).(*ebiten.Image), 46-face.Dx()/2, 19)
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
