// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"errors"
	"log"
	"strings"

	"grono.dev/opendivine/internal/game/osiris"
	"grono.dev/opendivine/pkg/assets/dialogue"
	"grono.dev/opendivine/pkg/assets/story"
)

type entryRules struct {
	*osiris.Runtime
	legacy          bool
	actors, regions map[string]story.Value
	inside          map[story.Value]bool
	group           uint32
	dialogs         map[string]uint32
	hideShroud      bool
}

func bindEntries(s *story.Story, session *dialogue.Session) (*entryRules, error) {
	e := &entryRules{Runtime: osiris.NewRuntime(s), actors: make(map[string]story.Value), regions: make(map[string]story.Value), inside: make(map[story.Value]bool), dialogs: make(map[string]uint32)}

	var flags []story.Symbol

	for _, sym := range s.Network.Tables.Symbols {
		v := story.Value{Type: uint32(sym.Type), Text: sym.Name}
		switch sym.Type {
		case story.SymbolNPC:
			e.actors[strings.TrimPrefix(sym.Name, "NPC_")] = v
		case story.SymbolRegion:
			e.regions[strings.TrimPrefix(sym.Name, "REGION_")] = v
		case story.SymbolDialogEvent:
			flags = append(flags, sym)
		}
	}

	if _, ok := e.actors["Hero"]; !ok {
		return nil, errors.New("story: missing hero symbol")
	}
	// Inventory updates can set flags silently. Sample the live session on
	// demand instead of maintaining a second copy from change callbacks.
	e.Live["DialogConditionTrue"] = func() [][]story.Value {
		var rows [][]story.Value

		for _, flag := range flags {
			if session.Event(flag.ID) {
				rows = append(rows, []story.Value{{Type: uint32(flag.Type), Text: flag.Name}})
			}
		}

		return rows
	}

	return e, nil
}

func (e *entryRules) emit(name string, args ...story.Value) {
	if err := e.Emit(name, args...); err != nil {
		log.Print(err)
	}
}

func (g *Game) dialogEventChanged(id uint32, value bool) {
	e := g.talk.entries

	flag, ok := e.Lookup(story.SymbolDialogEvent, id)
	if !ok || !g.talk.Active() {
		return
	}

	event := "DialogEventSet"
	if !value {
		event = "DialogEventCleared"
	}

	g.emitDialogEvent(event, flag)
}

func (g *Game) endConversation() {
	g.emitDialogEvent("DialogEnds")
}

func (g *Game) emitDialogEvent(name string, extra ...story.Value) {
	e := g.talk.entries
	dialog, ok := e.Lookup(story.SymbolDialog, e.group)

	speaker, known := e.actors[g.talk.speaker]
	if !ok || !known {
		return
	}

	args := append([]story.Value{dialog}, extra...)
	e.emit(name, append(args, e.actors["Hero"], speaker)...)
	e.emit(name, args...)
}

func (g *Game) sightFacts() [][]story.Value {
	actors := g.talk.entries.actors

	var rows [][]story.Value

	for i := range g.npcs[g.region] {
		n := &g.npcs[g.region][i]
		if target, ok := actors[n.name]; ok && g.heroSees(n) {
			rows = append(rows, []story.Value{actors["Hero"], target})
		}
	}

	return rows
}

// Test current positions, not the previous tick's enter/leave order. One
// teleport may cross several overlapping region boundaries at once.
func (g *Game) inRegionFacts() [][]story.Value {
	if g.namedRegions[g.region] == nil {
		return nil
	}

	e := g.talk.entries

	var rows [][]story.Value

	for _, r := range g.namedRegions[g.region].Records {
		region, ok := e.regions[r.Name]
		if !ok || int(r.WorldID) != g.region {
			continue
		}

		if r.Contains(g.player.X, g.player.Y) {
			rows = append(rows, []story.Value{e.actors["Hero"], region})
		}

		for _, n := range g.npcs[g.region] {
			if v, ok := e.actors[n.name]; ok && r.Contains(n.actor.X, n.actor.Y) {
				rows = append(rows, []story.Value{v, region})
			}
		}
	}

	return rows
}
