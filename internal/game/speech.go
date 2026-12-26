// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"image/color"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"grono.dev/opendivine/internal/game/mover"
	"grono.dev/opendivine/pkg/assets/agentclass"
)

type speech struct {
	lines     []agentclass.Speech
	remaining int
	speaker   string
}

func (g *Game) loadSpeech() {
	if len(g.scenes) == 0 {
		return
	}

	startup, err := os.ReadFile(filepath.Join(g.gameDir, "main/startup/data.000"))
	if err != nil {
		log.Print(err)
		return
	}

	mono, err := os.ReadFile(filepath.Join(g.gameDir, "localizations/english/mono.cmp"))
	if err != nil {
		log.Print(err)
		return
	}

	g.speeches = make(map[string][]agentclass.Speech)

	load := func(name string) {
		if name == "" || g.speeches[name] != nil {
			return
		}

		lines, err := agentclass.ReadSpeech(startup, mono, name)
		if err != nil {
			log.Print(err)
			return
		}

		g.speeches[name] = lines
	}
	for _, s := range g.scenes {
		load(s.message)
	}

	for _, rule := range g.talk.bindings.Speech.Sight {
		load(rule.Message)
	}
}

func (g *Game) sceneActor(name string) *npc {
	actors := g.npcs[g.region]
	for i := range actors {
		if actors[i].name == name {
			return &actors[i]
		}
	}

	return nil
}

func (g *Game) checkSightScene() bool {
	for i := range g.scenes {
		s := &g.scenes[i]
		if !s.done || s.second || s.target.data.Region != g.region {
			continue
		}

		for _, rule := range g.talk.bindings.Speech.Sight {
			if rule.Focus != s.target.name || g.talk.Event(rule.Unless) {
				continue
			}

			n := g.sceneActor(rule.Seen)
			if n == nil || g.heroSight == 0 || g.walkGrid == nil {
				continue
			}

			x, y := g.player.X, g.player.Y

			const sightCell = cellPx / 2 // sight uses the walk grid
			if mover.OctDistance(n.actor.X-x, n.actor.Y-y) > float64(g.heroSight*sightCell) || !g.walkGrid.ClearSight(int(x), int(y), int(n.actor.X), int(n.actor.Y)) {
				continue
			}

			if g.beginSpeech(s, rule.Message) {
				s.second = true
				return true
			}
		}
	}

	return false
}

func (g *Game) beginSpeech(s *exitScene, name string) bool {
	lines := g.speeches[name]
	if len(lines) == 0 {
		return false
	}

	g.cutaway = s
	s.playing = &speech{lines: lines}
	g.showLine(s)

	return true
}

func (g *Game) showLine(s *exitScene) {
	line := s.playing.lines[0]
	for _, n := range g.npcs[g.region] {
		if n.data.ID == line.Owner {
			s.playing.speaker = n.name
			break
		}
	}

	// Subtitle fallback until the original voice timing is available.
	s.playing.remaining = engineTPS * max(2, (len([]rune(line.Text))+24)/25)

	g.camX, g.camY = s.target.actor.CameraTarget()
	log.Printf("scene %d: %s: %s", s.id, s.playing.speaker, line.Text)
}

func (g *Game) stepSpeech(s *exitScene) {
	p := s.playing

	p.remaining--
	if p.remaining > 0 {
		return
	}

	line := p.lines[0]
	for _, act := range g.talk.bindings.Speech.Actions[line.Event] {
		if act.Delay != 0 {
			s.delay = act.Delay
			continue
		}

		n := g.sceneActor(act.NPC)
		if n == nil {
			continue
		}

		if act.FreezeEvent != 0 {
			n.actor.Frozen = true

			g.talk.SetEvent(act.FreezeEvent, true)
		} else if id, ok := n.sprites.frames[act.Frame]; ok {
			if n.startFrame(id) && n != s.target && !slices.Contains(s.others, n) {
				s.others = append(s.others, n)
			}
		}
	}

	p.lines = p.lines[1:]
	if len(p.lines) > 0 {
		g.showLine(s)
		return
	}

	s.playing = nil
	if s.delay != 0 {
		s.waiting = true
		return
	}

	g.finishScene(s)
}

func (g *Game) drawSpeech(screen *ebiten.Image) {
	p := g.cutaway.playing
	w := min(630, g.winW-32)
	text, rows := wrapDialogue(p.lines[0].Text, max(10, (w-32)/6))
	x, h := (g.winW-w)/2, 52+16*rows
	y := g.winH - h - 24
	vector.FillRect(screen, float32(x), float32(y), float32(w), float32(h), color.NRGBA{R: 15, G: 31, B: 30, A: 248}, false)
	vector.FillRect(screen, float32(x), float32(y), float32(w), 2, color.NRGBA{R: 239, G: 194, B: 126, A: 255}, false)
	ebitenutil.DebugPrintAt(screen, strings.ToUpper(p.speaker)+"    /    Space to continue", x+16, y+10)
	ebitenutil.DebugPrintAt(screen, text, x+16, y+33)
}
