// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"fmt"
	"image"
	"math"
	"os"
	"path/filepath"

	"grono.dev/opendivine/pkg/assets/dialogue"
	"grono.dev/opendivine/pkg/assets/story"
)

type conversation struct {
	*dialogue.Session
	bindings *story.DialogBindings
	speaker  string
	entries  *entryRules
	plate    dialogPlate
}

func loadConversation(dir string) (conversation, error) {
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

	entries, err := bindEntries(bindings.Story)
	if err != nil {
		return conversation{}, err
	}

	session.OnClose = entries.end

	c := conversation{Session: session, bindings: bindings, entries: entries}
	if err := c.plate.load(dir); err != nil {
		return conversation{}, fmt.Errorf("load dialogue plate: %w", err)
	}

	return c, nil
}

func (g *Game) talkTo(name string) bool {
	c := &g.talk

	group, ok := c.bindings.Defaults[name]
	if !ok || !c.Start(group) {
		return false
	}

	c.speaker = name
	c.plate.scroll = 0
	c.plate.history = nil
	c.plate.readingHistory = false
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
