// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"log"

	"grono.dev/opendivine/pkg/assets/agentclass"
	"grono.dev/opendivine/pkg/assets/region"
)

type exitScene struct {
	id, goal             uint32
	from, through        *region.Record
	target               *npc
	others               []*npc
	frame, ticks         int
	done                 bool
	message              string
	playing              *speech
	second               bool
	delay                uint32
	waiting              bool
	hideShroud           bool
	scripted, standalone bool
	cameraEvent          string
	cameraSpeed          float64
}

func (g *Game) bindScenes() {
	table := g.namedRegions[0]
	if table == nil {
		return
	}

	for _, rule := range g.talk.bindings.Scenes {
		s := exitScene{id: rule.ID, goal: rule.Goal, hideShroud: rule.HideShroud}

		for i := range table.Records {
			r := &table.Records[i]
			switch r.Name {
			case rule.From:
				s.from = r
			case rule.Through:
				s.through = r
			}
		}

		if s.from == nil || s.through == nil || s.from.WorldID != s.through.WorldID {
			continue
		}

		actors := g.npcs[int(s.from.WorldID)]
		for i := range actors {
			n := &actors[i]
			if n.name != rule.NPC {
				continue
			}

			if frame, ok := n.sprites.frames[rule.Frame]; ok {
				s.target, s.frame = n, frame
				s.message = g.talk.bindings.Speech.AfterFrame[[2]string{rule.NPC, rule.Frame}]
				g.scenes = append(g.scenes, s)
			}

			break
		}
	}
}

// The street can be saved while a follow-up walk is still in progress.
// Only resume on instruction boundaries in frames this scene can start.
func (g *Game) validScenePC(s *exitScene, n *npc, pc int) bool {
	lines := g.speeches[s.message]
	if s.second {
		for _, rule := range g.talk.bindings.Speech.Sight {
			if rule.Focus == s.target.name {
				lines = append(lines, g.speeches[rule.Message]...)
				break
			}
		}
	}

	allowed := false

	for i := 0; i < len(n.data.Program); {
		cmd := agentclass.ScriptInstruction(n.data.Program[i:])
		if cmd == nil {
			return false
		}

		if cmd[0] == agentclass.OpScriptFrameStart {
			allowed = n == s.target && int(cmd[1]) == s.frame

			for _, line := range lines {
				for _, action := range g.talk.bindings.Speech.Actions[line.Event] {
					if action.NPC == n.name && action.Frame != "" && n.sprites.frames[action.Frame] == int(cmd[1]) {
						allowed = true
					}
				}
			}
		} else if i == pc {
			return allowed
		}

		if cmd[0] == agentclass.OpScriptFrameEnd {
			allowed = false
		}

		i += len(cmd)
	}

	return false
}

// Check the edge on every step, not just at the end of a click. A single
// destination can carry the hero right through both region boundaries.
func (g *Game) checkExitScene(x, y float64) bool {
	for i := range g.scenes {
		s := &g.scenes[i]
		if s.done || !g.talk.entries.Active[s.goal] || int(s.from.WorldID) != g.region || !s.from.Contains(x, y) || s.from.Contains(g.player.X, g.player.Y) || !s.through.Contains(g.player.X, g.player.Y) {
			continue
		}

		if s.target.startFrame(s.frame) {
			g.cutaway = s
			g.stepScene()

			return true
		}
	}

	return false
}

func (g *Game) stepScene() {
	s := g.cutaway
	if s.waiting {
		if s.delay != 0 {
			s.delay--
			return
		}

		s.waiting = false
		g.finishScene(s)

		return
	}

	if s.playing != nil {
		g.stepSpeech(s)
		return
	}

	if s.scripted {
		g.stepStoryScene(s)
		return
	}

	s.ticks++
	p := s.target.data
	// Hold the view until the script ends. A blocked walk or an unsupported
	// command must never permanently lock the player out of the game.
	if s.ticks > 10*engineTPS {
		log.Printf("scene %d: timed out at script word %d", s.id, p.PC)
	} else if p.PC+1 >= len(p.Program) || p.Program[p.PC] != agentclass.OpScriptFrameEnd || int(p.Program[p.PC+1]) != s.frame {
		g.camX, g.camY = s.target.actor.CameraTarget()
		return
	} else {
		s.done = true
		delete(g.talk.entries.Active, s.goal)

		if g.beginSpeech(s, s.message) {
			return
		}
	}

	g.finishScene(s)
}

func (g *Game) finishScene(s *exitScene) {
	s.ticks = 0
	g.cutaway = nil
	g.camX, g.camY = g.player.X, g.player.Y
}
