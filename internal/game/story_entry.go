// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"errors"
	"log"
	"strings"

	"grono.dev/opendivine/internal/game/osiris"
	"grono.dev/opendivine/pkg/assets/story"
)

// Only direct rules in independent startup goals are active here. A goal with
// parents must wait for dependency processing, even if its event matches.
type entryRules struct {
	legacy         bool
	network        *osiris.Network
	entered, ended osiris.Handle
	actors         map[string]osiris.Value
	regions        map[string]osiris.Value
	inside         map[osiris.Value]bool
	active         map[uint32]bool
	group          uint32
	speaker        string
	pending        string
}

func bindEntries(s *story.Story) (*entryRules, error) {
	e := &entryRules{network: osiris.NewNetwork(), actors: make(map[string]osiris.Value), regions: make(map[string]osiris.Value), inside: make(map[osiris.Value]bool), active: make(map[uint32]bool)}

	for _, sym := range s.Network.Tables.Symbols {
		if sym.Type != story.SymbolNPC && sym.Type != story.SymbolRegion {
			continue
		}

		v, err := osiris.NewValue(osiris.Type(sym.Type), sym.ID)
		if err != nil {
			return nil, err
		}

		if sym.Type == story.SymbolNPC {
			e.actors[strings.TrimPrefix(sym.Name, "NPC_")] = v
		} else {
			e.regions[strings.TrimPrefix(sym.Name, "REGION_")] = v
		}
	}

	if e.actors["Hero"] == 0 {
		return nil, errors.New("story: missing hero symbol")
	}

	for _, g := range s.Goals {
		if len(g.Parents) == 0 && g.State == 0 && g.Flags == 0 {
			e.active[g.ID] = true
		}
	}

	active := func(id uint32) bool { return e.active[id] }

	var err error

	e.entered, err = e.network.BindDirect(s, "NpcEntersRegion", []osiris.Type{osiris.TypeNPC, osiris.TypeRegion}, active, e.greet)
	if err != nil {
		return nil, err
	}

	e.ended, err = e.network.BindDirect(s, "DialogEnds", []osiris.Type{osiris.TypeDialog, osiris.TypeNPC, osiris.TypeNPC}, active, e.complete)
	if err != nil {
		return nil, err
	}

	return e, nil
}

func (e *entryRules) greet(_ uint32, actions []story.Action) {
	for _, a := range actions {
		if a.Name != "SetAndStartDialog" || a.Negate || len(a.Arguments) != 1 {
			continue
		}

		npc := a.Arguments[0].Value
		if npc.Type == uint32(story.SymbolNPC) && e.pending == "" {
			e.pending = strings.TrimPrefix(npc.Text, "NPC_")
		}
	}
}

func (e *entryRules) complete(id uint32, actions []story.Action) {
	for _, a := range actions {
		if a.Name == "" && a.Goal > 0 && uint32(a.Goal) == id {
			delete(e.active, id)
		}
	}
}

func (e *entryRules) enter(name string, id osiris.Value, start func(string) bool) bool {
	e.pending = ""
	if err := e.network.AssertEvent(e.entered, osiris.Tuple{e.actors["Hero"], id}); err != nil {
		log.Printf("enter %s: %v", name, err)
		return false
	}

	return e.pending != "" && start(e.pending)
}

func (e *entryRules) end() {
	speaker, ok := e.actors[e.speaker]
	if !ok {
		return
	}

	group, err := osiris.NewValue(osiris.TypeDialog, e.group)
	if err == nil {
		err = e.network.AssertEvent(e.ended, osiris.Tuple{group, e.actors["Hero"], speaker})
	}

	if err != nil {
		log.Printf("dialogue end %d: %v", e.group, err)
	}
}
