// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"fmt"
	"image"
	"math"
	"os"
	"path/filepath"

	"grono.dev/opendivine/internal/game/mover"
	"grono.dev/opendivine/pkg/assets/dialogue"
	"grono.dev/opendivine/pkg/assets/story"
)

type conversation struct {
	*dialogue.Session
	bindings      *story.DialogBindings
	speaker       string
	entries       *entryRules
	plate         dialogPlate
	closeDisabled bool
}

func loadConversation(dir string, ui *plateAssets) (conversation, error) {
	startup := filepath.Join(dir, "main", "startup")
	locale := localizationDir(dir)

	data, err := os.ReadFile(filepath.Join(startup, "story.000"))
	if err != nil {
		return conversation{}, err
	}

	bindings, err := story.DefaultDialogs(data)
	if err != nil {
		return conversation{}, err
	}

	data, err = os.ReadFile(filepath.Join(locale, "dialogtxt.dat"))
	if err != nil {
		return conversation{}, err
	}

	lines, err := dialogue.DecodeText(data)
	if err != nil {
		return conversation{}, err
	}

	graph, err := os.ReadFile(filepath.Join(locale, "dialogs.div"))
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

	entries, err := bindEntries(bindings.Story, session)
	if err != nil {
		return conversation{}, err
	}

	c := conversation{Session: session, bindings: bindings, entries: entries}
	if err := c.plate.load(dir, ui); err != nil {
		return conversation{}, fmt.Errorf("load dialogue plate: %w", err)
	}

	return c, nil
}

func (g *Game) talkTo(name string) bool {
	group, ok := g.talk.bindings.Defaults[name]
	return ok && g.startDialog(name, group)
}

func (g *Game) startDialog(name string, group uint32) bool {
	c := &g.talk
	if c.Active() {
		return false
	}

	// The greeting itself can raise dialogue events.
	c.speaker = name

	c.entries.group = group
	if !c.Start(group) {
		return false
	}

	// Both clicks and scripted greetings turn the hero toward the speaker
	// (div.exe 0x4a5905, 0x513a57). The speaker follows its own script.
	if n := g.sceneActor(name); n != nil && g.player != nil {
		g.player.Step(0, 0, false)

		if dx, dy := n.actor.X-g.player.X, n.actor.Y-g.player.Y; dx != 0 || dy != 0 {
			g.player.Face(dx, dy)
		}
	}

	c.plate.scroll = 0
	c.plate.drag.active = false
	c.plate.history = nil
	c.plate.readingHistory = false
	g.hasDest = false
	g.steering = false

	return true
}

func (g *Game) checkGreeting() {
	if g.talk.Session == nil || g.talk.Active() || g.namedRegions[g.region] == nil {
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
		// Exit triggers still belong to checkExitScene.
		if !inside {
			continue
		}

		e.emit("NpcEntersRegion", e.actors["Hero"], id)

		if g.talk.Active() || g.cutaway != nil {
			return
		}
	}
}

func (g *Game) dialogNPCAt(x, y float64) string {
	if g.talk.Session == nil {
		return ""
	}

	// div.exe 0x440753 rejects dialogue candidates at octagonal distance
	// >= 0xc0. Object use has a separate, shorter reach.
	const dialogRange = 192

	for _, n := range g.npcs[g.region] {
		if n.data.Hidden {
			continue
		}

		c := n.actor
		if mover.OctDistance(g.player.X-c.X, g.player.Y-c.Y) >= dialogRange {
			continue
		}

		px := int(math.Floor(x-c.X)) + c.ClassAnchorX

		py := int(math.Floor(y-c.Y)) + c.ClassAnchorY
		if _, ok := g.talk.bindings.Defaults[n.name]; ok && image.Pt(px, py).In(c.StandingSprite.Bounds()) {
			return n.name
		}
	}

	return ""
}
