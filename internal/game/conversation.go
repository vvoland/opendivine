// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"grono.dev/opendivine/pkg/assets/dialogue"
	"grono.dev/opendivine/pkg/assets/story"
)

type conversation struct {
	*dialogue.Session
	bindings *story.DialogBindings
	speaker  string
	entries  *entryRules
}

func loadConversation(dir string) (conversation, error) {
	startup := filepath.Join(dir, "main", "startup")
	english := filepath.Join(dir, "localizations", "english")

	data, err := os.ReadFile(filepath.Join(startup, "story.000"))
	if err != nil {
		return conversation{}, err
	}

	bindings, err := story.DefaultDialogs(data)
	if err != nil {
		return conversation{}, err
	}

	data, err = os.ReadFile(filepath.Join(english, "dialogtxt.dat"))
	if err != nil {
		return conversation{}, err
	}

	lines, err := dialogue.DecodeText(data)
	if err != nil {
		return conversation{}, err
	}

	graph, err := os.ReadFile(filepath.Join(english, "dialogs.div"))
	if err != nil {
		return conversation{}, err
	}

	state, err := os.ReadFile(filepath.Join(startup, "dialogs.000"))
	if err != nil {
		return conversation{}, err
	}

	session, err := dialogue.Decode(graph, state, lines)
	if err != nil {
		return conversation{}, err
	}

	entries, err := bindEntries(bindings.Story)
	if err != nil {
		return conversation{}, err
	}

	session.OnClose = entries.end

	return conversation{Session: session, bindings: bindings, entries: entries}, nil
}

func (g *Game) talkTo(name string) bool {
	c := &g.talk

	group, ok := c.bindings.Defaults[name]
	if !ok || !c.Start(group) {
		return false
	}

	c.speaker = name
	c.entries.group, c.entries.speaker = group, name
	g.hasDest = false
	g.steering = false

	return true
}

func (g *Game) checkGreeting() {
	if g.talk.Session == nil || g.hasDest || g.mover.Moving() || g.namedRegions[g.region] == nil {
		return
	}

	e := g.talk.entries
	for _, r := range g.namedRegions[g.region].Records {
		id, ok := e.regions[r.Name]
		if !ok {
			continue
		}

		inside := int(r.WorldID) == g.region && r.Contains(g.player.X, g.player.Y)
		if inside == e.inside[id] {
			continue
		}

		e.inside[id] = inside
		if inside && e.enter(r.Name, id, g.talkTo) {
			return
		}
	}
}

func (g *Game) clickNPC(x, y float64) bool {
	if g.talk.Session == nil {
		return false
	}

	for _, n := range g.npcs[g.region] {
		c := n.actor
		if math.Hypot(g.player.X-c.X, g.player.Y-c.Y) > useReach {
			continue
		}

		px := int(math.Floor(x-c.X)) + c.ClassAnchorX

		py := int(math.Floor(y-c.Y)) + c.ClassAnchorY
		if image.Pt(px, py).In(c.StandingSprite.Bounds()) && g.talkTo(n.name) {
			return true
		}
	}

	return false
}

type replyButton struct {
	box   image.Rectangle
	label string
}

// The debug font has a 6px advance and 16px line height.
func wrapDialogue(line string, cols int) (string, int) {
	var text strings.Builder

	column, rows := 0, 1
	for word := range strings.FieldsSeq(line) {
		if column > 0 && column+1+len(word) > cols {
			text.WriteByte('\n')

			column = 0
			rows++
		}

		if column > 0 {
			text.WriteByte(' ')

			column++
		}

		text.WriteString(word)
		column += len(word)
	}

	return text.String(), rows
}

func (g *Game) greetingLayout() (image.Rectangle, string, []replyButton) {
	w := min(600, g.winW-16)
	x := (g.winW - w) / 2
	cols := (w - 32) / 6
	text, rows := wrapDialogue(g.talk.Answer().Text, cols)
	buttons := make([]replyButton, max(1, g.talk.ReplyCount()))
	top := g.winH - 28

	for i := len(buttons) - 1; i >= 0; i-- {
		label := "1. Leave"
		if g.talk.ReplyCount() > 0 {
			label = fmt.Sprintf("%d. %s", i+1, g.talk.Reply(i).Text)
		}

		label, height := wrapDialogue(label, cols-1)
		bottom := top - 4
		top -= 16 + 16*height
		buttons[i] = replyButton{image.Rect(x+12, top, x+w-12, bottom), label}
	}

	return image.Rect(x, top-48-rows*16, x+w, g.winH-16), text, buttons
}

func (g *Game) updateGreeting() {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		g.talk.Close()
		return
	}

	_, _, buttons := g.greetingLayout()
	for i, b := range buttons {
		if (i < 9 && inpututil.IsKeyJustPressed(ebiten.Key1+ebiten.Key(i))) ||
			(inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) && image.Pt(ebiten.CursorPosition()).In(b.box)) {
			if g.talk.ReplyCount() == 0 {
				g.talk.Close()
			} else {
				g.talk.Choose(i)
			}

			return
		}
	}
}

func (g *Game) drawGreeting(screen *ebiten.Image) {
	box, line, buttons := g.greetingLayout()
	fill := func(r image.Rectangle, c color.NRGBA) {
		vector.FillRect(screen, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), c, false)
	}
	fill(box, color.NRGBA{183, 142, 78, 255})
	fill(box.Inset(2), color.NRGBA{13, 30, 30, 255})
	ebitenutil.DebugPrintAt(screen, strings.ToUpper(g.talk.speaker)+"    /    Choose a reply or press Esc to leave", box.Min.X+16, box.Min.Y+8)
	ebitenutil.DebugPrintAt(screen, line, box.Min.X+16, box.Min.Y+32)

	for _, b := range buttons {
		c := color.NRGBA{34, 54, 53, 255}
		if image.Pt(ebiten.CursorPosition()).In(b.box) {
			c = color.NRGBA{98, 76, 43, 255}
		}

		fill(b.box, c)
		ebitenutil.DebugPrintAt(screen, b.label, b.box.Min.X+6, b.box.Min.Y+6)
	}
}
