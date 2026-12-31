// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"

	"grono.dev/opendivine/internal/game/mover"
	"grono.dev/opendivine/pkg/assets/agentclass"
	"grono.dev/opendivine/pkg/assets/story"
)

type speech struct {
	lines     []agentclass.Speech
	remaining int
	speaker   string
}

func (g *Game) loadSpeech() {
	var names []string
	for _, s := range g.scenes {
		names = append(names, s.message)
	}

	for _, rule := range g.talk.bindings.Speech.Sight {
		names = append(names, rule.Message)
	}

	g.loadMonologues(names...)
}

func (g *Game) loadMonologues(names ...string) {
	if len(names) == 0 {
		return
	}

	startup, err := os.ReadFile(filepath.Join(g.gameDir, "main/startup/data.000"))
	if err != nil {
		log.Print(err)
		return
	}

	mono, err := os.ReadFile(filepath.Join(localizationDir(g.gameDir), "mono.cmp"))
	if err != nil {
		log.Print(err)
		return
	}

	if g.speeches == nil {
		g.speeches = make(map[string][]agentclass.Speech)
	}

	for _, name := range names {
		if name == "" || g.speeches[name] != nil {
			continue
		}

		lines, err := agentclass.ReadSpeech(startup, mono, name)
		if err != nil {
			log.Print(err)
			continue
		}

		g.speeches[name] = lines
	}
}

func (g *Game) storySpeech(name string) {
	if g.speeches[name] == nil {
		g.loadMonologues(name)
	}

	s := g.cutaway
	if s == nil {
		s = &exitScene{scripted: true, standalone: true}
	}

	g.beginSpeech(s, name)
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

func (g *Game) heroSees(n *npc) bool {
	if n == nil || n.data.Hidden || g.heroSight == 0 || g.walkGrid == nil {
		return false
	}

	x, y := g.player.X, g.player.Y

	const sightCell = cellPx / 2

	return mover.OctDistance(n.actor.X-x, n.actor.Y-y) <= float64(g.heroSight*sightCell) && g.walkGrid.ClearSight(int(x), int(y), int(n.actor.X), int(n.actor.Y))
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

			if !g.heroSees(g.sceneActor(rule.Seen)) {
				continue
			}

			if g.beginSpeech(s, rule.Message) {
				s.hideShroud = rule.HideShroud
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
	g.talk.plate.scroll = 0
	g.talk.plate.drag.active = false

	line := s.playing.lines[0]
	for _, n := range g.npcs[g.region] {
		if n.data.ID == line.Owner {
			s.playing.speaker = n.name
			break
		}
	}

	// Keep subtitle timing for silent lines or unavailable recordings.
	s.playing.remaining = engineTPS * max(2, (len([]rune(line.Text))+24)/25)
	if g.voicePlaying != nil && line.Owner != 0 {
		g.talk.OnVoice(fmt.Sprintf("mv_%d", line.Voice))

		if g.voicePlaying() {
			s.playing.remaining = -1 // wait for playback; skip sets this to zero
		}
	}

	if s.target != nil {
		g.camX, g.camY = s.target.actor.CameraTarget()
	}

	log.Printf("scene %d: %s: %s", s.id, s.playing.speaker, line.Text)
}

func (g *Game) stepSpeech(s *exitScene) {
	p := s.playing

	if p.remaining < 0 && g.voicePlaying() {
		return
	}

	if p.remaining > 1 {
		p.remaining--
		return
	}

	if g.voicePlaying != nil && g.voicePlaying() {
		g.talk.OnVoice("")
	}

	line := p.lines[0]
	if s.scripted {
		p.lines = p.lines[1:]
		if len(p.lines) == 0 {
			s.playing = nil
			if s.standalone {
				g.finishScene(s)
			}
		}

		if line.Event != "" {
			g.talk.entries.emit("MonologueEvent", story.Value{Type: uint32(story.SymbolEngine), Text: "ENGINE_GAME"}, story.Value{Type: 3, Text: line.Event})
		}

		if s.playing == p {
			g.showLine(s)
		}

		return
	}

	for _, act := range g.talk.bindings.Speech.Actions[line.Event] {
		if act.Delay != 0 {
			s.delay = act.Delay
			continue
		}

		if act.Event != 0 {
			g.talk.SetEvent(act.Event, act.Enabled)
			continue
		}

		n := g.sceneActor(act.NPC)
		if n == nil {
			continue
		}

		if act.Caster != "" {
			// Only the scripted level-99 freeze is understood. Do not turn
			// lower-level casts into permanent status changes.
			if act.Spell == 5 && act.Level == 99 && g.sceneActor(act.Caster) != nil {
				n.actor.Frozen = true
				if n != s.target && !slices.Contains(s.others, n) {
					s.others = append(s.others, n)
				}
			}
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
