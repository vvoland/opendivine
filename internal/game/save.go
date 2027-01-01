// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"

	"grono.dev/opendivine/internal/game/character"
	"grono.dev/opendivine/internal/game/collision"
	"grono.dev/opendivine/internal/game/mover"
	"grono.dev/opendivine/pkg/assets/agentclass"
	"grono.dev/opendivine/pkg/assets/dialogue"
	"grono.dev/opendivine/pkg/assets/objects"
	"grono.dev/opendivine/pkg/assets/story"
)

// OpenDivine's own format. Never open an original game save for writing.
type saveGame struct {
	Version           int
	Class             string
	HeroName          string `json:",omitempty"`
	Portrait          int    `json:",omitempty"`
	Difficulty        int
	Region, Direction int
	AlwaysRun         bool `json:",omitempty"`
	Combat            bool `json:",omitempty"`
	StaminaSpent      int  `json:",omitempty"`
	X, Y              float64
	Items             []int
	Conditions        []itemCondition     `json:",omitempty"`
	ItemPositions     map[int]image.Point `json:",omitempty"` // legacy, by class
	BagPositions      map[int]image.Point `json:",omitempty"` // by item index
	Worn              map[string]int      `json:",omitempty"`
	Taken, Doors      []placement
	ChangedObjects    []placement    `json:",omitempty"` // legacy single-step changes
	Objects           []objectChange `json:",omitempty"`
	Dialogue          dialogue.Progress
	Greetings         []string // pending region names in older saves
	ActiveGoals       []uint32
	EnteredRegions    []string                   `json:",omitempty"`
	StoryActors       []storyActorState          `json:",omitempty"`
	HeroScript        *savedScriptStats          `json:",omitempty"`
	StoryChanges      map[uint32][][]story.Value `json:",omitempty"`
	Counters          map[string]int             `json:",omitempty"`
	Timers            []storyTimer               `json:",omitempty"`
	Effects           storyEffects               `json:",omitzero"`
	Quests            []uint32
	LatestQuest       int `json:",omitempty"` // one-based; zero for older saves
	Status            map[uint32]uint32
	Scenes            []savedScene `json:",omitempty"`
}

type objectChange struct {
	placement
	Kind     int
	Broken   bool  `json:",omitempty"`
	Unlocked bool  `json:",omitempty"`
	Usable   *bool `json:",omitempty"`
	Visible  *bool `json:",omitempty"`
	Looted   []int `json:",omitempty"`
}

func (g *Game) recordObject(in *objectInst) {
	if g.changedObjects == nil {
		g.changedObjects = make(map[placement]objectChange)
	}

	key := placement{g.region, in.ordinal}
	change := g.changedObjects[key]
	change.placement, change.Kind, change.Broken = key, in.ObjID, in.state.Flags&objects.SBroken != 0
	change.Unlocked = (in.ToggleCollider || in.landing != nil) && !in.locked()
	g.changedObjects[key] = change
}

func (g *Game) restoreObject(in *objectInst, change objectChange) {
	if change.Kind < 0 {
		// Old saves recorded only a switch or one terminal break per placement.
		if next, ok := g.catalog.BreakTarget(in.ObjID); ok {
			change.Kind, change.Broken = next, true
		} else if next, ok := in.state.Transform(); ok && next > 0 && next < len(g.catalog.Entries) {
			change.Kind = next
		} else {
			return
		}

		g.changedObjects[change.placement] = change
	}

	if change.Kind != in.ObjID || change.Broken {
		g.replaceKind(in, change.Kind, change.Broken)
	}

	if change.Unlocked {
		in.state.Flags &^= objects.SLocked
	}

	if change.Visible != nil {
		in.setVisible(*change.Visible)
	}

	if in.contents != nil {
		for _, slot := range change.Looted {
			in.contents.Remove(slot)
		}
	}
}

type savedScene struct {
	ID     uint32
	Second bool
	savedActor
	Others []savedActor `json:",omitempty"`
}

type savedActor struct {
	Name       string
	X, Y       float64
	PC, Facing int
	Frozen     bool
	Wait       int
}

type storyActorState struct {
	Name           string
	ID             int `json:",omitempty"`
	Region, Facing int
	X, Y           float64
	Visible        *bool        `json:",omitempty"`
	AttackTarget   *int         `json:",omitempty"`
	Script         *savedScript `json:",omitempty"`
}

type savedScriptStats struct {
	Sight   int
	Running bool
}

type savedScript struct {
	savedScriptStats
	PC, Loop, Wait             int
	Frame                      string `json:",omitempty"`
	Action, AnimIdx, AnimTick  int
	LoopAction, Moving, Frozen bool
	Leg                        *mover.Leg `json:",omitempty"`
}

func snapshotStoryActor(n *npc) storyActorState {
	p, c := n.data, n.actor
	visible := !p.Hidden

	return storyActorState{
		Name: n.name, ID: p.ID, Region: p.Region, Facing: n.facing, X: c.X, Y: c.Y, Visible: &visible,
		AttackTarget: n.attackTarget,
		Script: &savedScript{
			savedScriptStats: savedScriptStats{Sight: p.Sight, Running: p.Running},
			PC:               p.PC, Loop: p.Loop, Wait: n.wait, Frame: n.storyFrame,
			Action: n.action, AnimIdx: c.AnimIdx, AnimTick: c.AnimTick,
			LoopAction: n.loopAction, Moving: c.Moving, Frozen: c.Frozen, Leg: n.walk.ActiveLeg(),
		},
	}
}

func snapshotActor(n *npc) savedActor {
	return savedActor{Name: n.name, X: n.actor.X, Y: n.actor.Y, PC: n.data.PC, Facing: n.facing, Frozen: n.actor.Frozen, Wait: n.wait}
}

func quicksavePath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(dir, "opendivine", "quicksave.json"), nil
}

func (g *Game) save(path string) error {
	if g.talk.Session == nil || g.catalog == nil || g.journal.status == nil {
		return errors.New("game data unavailable")
	}

	if g.talk.Active() || g.mover.Moving() || g.hasDest || g.cutaway != nil {
		return errors.New("finish moving or talking first")
	}

	saved := saveGame{
		Version: 1, Class: g.cfg.Class, Region: g.region, Direction: g.player.Dir,
		AlwaysRun: g.alwaysRun, Combat: g.player.Combat, StaminaSpent: g.staminaSpent,
		HeroName: g.cfg.HeroName, Portrait: g.cfg.Portrait,
		Difficulty: g.cfg.Difficulty,
		X:          g.player.X, Y: g.player.Y, Items: g.bag.items, Worn: g.bag.worn,
		BagPositions: g.bag.positions,
		Conditions:   g.bag.conditions,
		Taken:        slices.Collect(maps.Keys(g.bag.taken)), Doors: slices.Collect(maps.Keys(g.changedDoors)),
		Dialogue: g.talk.Progress(), ActiveGoals: slices.Sorted(maps.Keys(g.talk.entries.Active)),
		StoryChanges: g.talk.entries.Changes,
		Counters:     g.counters,
		Timers:       g.timers,
		Effects:      g.effects,
		Quests:       g.journal.entries, Status: g.journal.status,
		LatestQuest: min(g.journal.latest+1, len(g.journal.entries)),
	}
	for _, change := range g.changedObjects {
		if change.Kind < 0 {
			saved.ChangedObjects = append(saved.ChangedObjects, change.placement)
		} else {
			saved.Objects = append(saved.Objects, change)
		}
	}
	// An empty list means no remaining goals or greetings, unlike null.
	if saved.ActiveGoals == nil {
		saved.ActiveGoals = []uint32{}
	}

	for name, id := range g.talk.entries.regions {
		if g.talk.entries.inside[id] {
			saved.EnteredRegions = append(saved.EnteredRegions, name)
		}
	}

	if g.heroScript.scripted {
		saved.HeroScript = &savedScriptStats{Sight: g.heroSight, Running: g.heroScript.data.Running}
	}

	for _, actors := range g.npcs {
		for i := range actors {
			if actors[i].scripted {
				saved.StoryActors = append(saved.StoryActors, snapshotStoryActor(&actors[i]))
			}
		}
	}

	if g.talk.entries.legacy {
		saved.Greetings = slices.Sorted(maps.Keys(g.talk.entries.regions))
		if saved.Greetings == nil {
			saved.Greetings = []string{}
		}
	}

	for _, s := range g.scenes {
		if s.done {
			state := savedScene{ID: s.id, Second: s.second, savedActor: snapshotActor(s.target)}
			for _, other := range s.others {
				state.Others = append(state.Others, snapshotActor(other))
			}

			saved.Scenes = append(saved.Scenes, state)
		}
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}

	// Stage beside the old slot so a failed write leaves it intact.
	f, err := os.CreateTemp(dir, ".quicksave-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())

	err = json.NewEncoder(f).Encode(saved)
	if err == nil {
		err = f.Sync()
	}

	if closeErr := f.Close(); err == nil {
		err = closeErr
	}

	if err != nil {
		return err
	}

	return os.Rename(f.Name(), path)
}

func loadGame(cfg Config, path string) (*Game, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	const limit = 8 << 20

	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return nil, err
	}

	if len(data) > limit {
		return nil, errors.New("save too large")
	}

	saved := saveGame{Difficulty: 1}
	if err := json.Unmarshal(data, &saved); err != nil {
		return nil, fmt.Errorf("decode save: %w", err)
	}

	if saved.Version != 1 || saved.Region < 0 || saved.Region > 4 || saved.Direction < 0 || saved.Direction > 7 ||
		saved.X < 0 || saved.X >= worldXPx || saved.Y < 0 || saved.Y >= worldYPx {
		return nil, errors.New("invalid save header or position")
	}
	// The class is used as a path component by the character loader.
	switch saved.Class {
	case "surm", "surf", "warm", "warf", "wizm", "wizf":
		cfg.Class = saved.Class
	default:
		return nil, errors.New("invalid saved class")
	}

	cfg.Region, cfg.PosX, cfg.PosY = saved.Region, saved.X, saved.Y

	cfg.HeroName, cfg.Portrait = saved.HeroName, saved.Portrait
	if saved.Difficulty < 0 || saved.Difficulty > 2 {
		return nil, errors.New("invalid saved difficulty")
	}

	cfg.Difficulty = saved.Difficulty

	return newGame(cfg, &saved)
}

// Apply placement changes before building the collision grid.
func (g *Game) restoreWorld(s *saveGame) error {
	if g.talk.Session == nil || g.catalog == nil {
		return errors.New("missing save dependencies")
	}

	if err := g.talk.RestoreProgress(s.Dialogue); err != nil {
		return err
	}

	g.player.Dir = s.Direction

	g.alwaysRun = s.AlwaysRun
	if s.StaminaSpent != 0 {
		stats := g.player.Startup
		if stats == nil || s.StaminaSpent < 0 || s.StaminaSpent > stats.MaxStamina*staminaUnit {
			return errors.New("invalid saved stamina")
		}

		g.staminaSpent = s.StaminaSpent
		stats.Stamina = (stats.MaxStamina*staminaUnit - g.staminaSpent) / staminaUnit
	}

	g.bag.taken = make(map[placement]bool)

	g.changedDoors = make(map[placement]bool)

	g.changedObjects = make(map[placement]objectChange)
	for _, group := range []struct {
		keys []placement
		dst  map[placement]bool
	}{{s.Taken, g.bag.taken}, {s.Doors, g.changedDoors}} {
		for _, key := range group.keys {
			if key.Region < 0 || key.Region > 4 || key.Ordinal < 1 || g.bag.taken[key] || g.changedDoors[key] {
				return errors.New("invalid saved placement")
			}

			group.dst[key] = true
		}
	}

	for _, key := range s.ChangedObjects {
		s.Objects = append(s.Objects, objectChange{placement: key, Kind: -1})
	}

	for _, change := range s.Objects {
		_, duplicate := g.changedObjects[change.placement]
		if duplicate || change.Region < 0 || change.Region > 4 || change.Ordinal < 1 || change.Kind < -1 || change.Kind == 0 || change.Kind >= len(g.catalog.Entries) {
			return errors.New("invalid saved object change")
		}

		g.changedObjects[change.placement] = change
	}

	for _, id := range s.Items {
		if id < 0 || id >= len(g.catalog.Entries) {
			return errors.New("invalid saved item")
		}
	}

	g.bag.items = s.Items
	for _, c := range s.Conditions {
		if c.Region < 0 || c.Region > 4 || c.Ordinal < 1 || c.Carried < 0 || c.Carried > len(s.Items) || c.Current < 1 || c.Current > c.Maximum {
			return errors.New("invalid saved item condition")
		}
	}

	g.bag.conditions = s.Conditions
	g.bag.positions = make(map[int]image.Point)

	for class, pt := range s.ItemPositions {
		i := slices.Index(s.Items, class)
		if !pt.In(bagArea) || i < 0 {
			return errors.New("invalid saved item position")
		}

		g.bag.positions[i] = pt
	}

	for i, pt := range s.BagPositions {
		if !pt.In(bagArea) || i < 0 || i >= len(s.Items) {
			return errors.New("invalid saved item position")
		}

		g.bag.positions[i] = pt
	}

	for slot, index := range s.Worn {
		if !g.equip(slot, index) {
			return errors.New("invalid saved equipment")
		}
	}

	g.setCombat(s.Combat)

	for class := range g.talk.bindings.Carry {
		g.syncCarried(int(class))
	}

	// Legacy files only store regions whose greeting has not fired. Retain
	// that restriction across subsequent saves as well as goal completion.
	e := g.talk.entries
	if s.ActiveGoals == nil || s.Greetings != nil {
		e.legacy = true
		for region := range e.regions {
			if !slices.Contains(s.Greetings, region) {
				delete(e.regions, region)
			}
		}
	}

	for _, name := range s.EnteredRegions {
		if id, ok := e.regions[name]; ok {
			e.inside[id] = true
		}
	}

	g.counters = s.Counters
	g.timers = s.Timers
	g.effects = s.Effects

	return e.Restore(s.ActiveGoals, s.StoryChanges)
}

func (g *Game) restoreScenes(s *saveGame) error {
	if hero := s.HeroScript; hero != nil {
		if g.heroScript.data == nil || !hero.valid(g.heroScript.data) {
			return errors.New("invalid saved hero script")
		}

		g.heroSight = hero.Sight
		g.heroScript.data.Sight, g.heroScript.data.Running = hero.Sight, hero.Running
		g.heroScript.scripted = true
	}

	for _, state := range s.StoryActors {
		actors := g.npcs[state.Region]

		i := slices.IndexFunc(actors, func(n npc) bool { return n.name == state.Name && (state.ID == 0 || state.ID == n.data.ID) })
		if i < 0 || actors[i].scripted || state.X < 0 || state.X >= worldXPx || state.Y < 0 || state.Y >= worldYPx || state.Facing < 0 || state.Facing >= 16 {
			return errors.New("invalid story actor")
		}

		n := &actors[i]

		n.actor.X, n.actor.Y, n.facing, n.scripted = state.X, state.Y, state.Facing, true

		n.attackTarget = state.AttackTarget
		if state.Visible != nil {
			n.data.Hidden = !*state.Visible
		}

		if state.Script != nil && !n.restoreScript(state.Script) {
			return fmt.Errorf("invalid saved script for %q", n.name)
		}

		n.setFrame()
	}

	for _, state := range s.Scenes {
		i := slices.IndexFunc(g.scenes, func(scene exitScene) bool { return scene.id == state.ID })
		if i < 0 || g.scenes[i].done {
			return errors.New("invalid saved scene")
		}

		scene := &g.scenes[i]

		scene.done, scene.second = true, state.Second
		if err := g.restoreActor(scene, scene.target, state.savedActor); err != nil {
			return err
		}

		for _, other := range state.Others {
			actors := g.npcs[scene.target.data.Region]

			idx := slices.IndexFunc(actors, func(n npc) bool { return n.name == other.Name })
			if idx < 0 || &actors[idx] == scene.target || slices.Contains(scene.others, &actors[idx]) {
				return errors.New("invalid scene actor")
			}

			if err := g.restoreActor(scene, &actors[idx], other); err != nil {
				return err
			}

			scene.others = append(scene.others, &actors[idx])
		}
	}

	return nil
}

func (s savedScriptStats) valid(p *agentclass.NPC) bool {
	return s.Sight >= 0 && s.Sight <= 65535 && (!s.Running || !p.CannotRun)
}

// Only resume on instruction boundaries, never on a frame marker or loop
// opcode that merely occurs as an operand.
func (n *npc) validScriptCursor(s *savedScript) bool {
	p := n.data
	// A backward jump can leave the loop marker ahead of the cursor.
	pcOK, loopOK := false, s.Loop == p.Loop
	frame, known := n.sprites.frames[s.Frame]
	active := -1

	for pc := 0; pc <= len(p.Program); {
		if pc == s.PC {
			pcOK = s.Frame == "" || known && frame == active
		}

		if pcOK && loopOK {
			return true
		}

		cmd := agentclass.ScriptInstruction(p.Program[pc:])
		if cmd == nil {
			return false
		}

		switch cmd[0] {
		case agentclass.OpSetLoopPoint:
			loopOK = loopOK || s.Loop == pc
		case agentclass.OpScriptFrameStart:
			active = int(cmd[1])
		case agentclass.OpScriptFrameEnd:
			active = -1
		}

		pc += len(cmd)
	}

	return false
}

func (n *npc) restoreScript(s *savedScript) bool {
	p, c := n.data, n.actor
	if !s.valid(p) || s.Wait < 0 || s.Wait > 65535 || !n.validScriptCursor(s) ||
		s.Action < 0 || s.Action >= len(p.Actions) || len(p.Actions[s.Action]) == 0 ||
		s.AnimIdx < 0 || s.AnimIdx > 1<<31-1 || s.AnimTick < 0 {
		return false
	}

	period := character.PlaybackPeriod(p.Playback[s.Action], len(p.Actions[s.Action]))
	if s.AnimTick >= max(1, period) {
		return false
	}

	if leg := s.Leg; leg != nil {
		speed := float64(p.WalkSpeed)
		if leg.Speed != speed && (p.CannotRun || leg.Speed != 2*speed) {
			return false
		}

		n.walk = mover.New(nil, collision.MoverMask, c.X, c.Y, leg.Speed)
		if !n.walk.ResumeLeg(*leg) {
			return false
		}
	}

	p.Sight, p.Running, p.PC, p.Loop = s.Sight, s.Running, s.PC, s.Loop
	n.wait, n.storyFrame = s.Wait, s.Frame
	n.action, n.loopAction = s.Action, s.LoopAction
	c.AnimIdx, c.AnimTick, c.Moving, c.Frozen = s.AnimIdx, s.AnimTick, s.Moving, s.Frozen

	return true
}

func (g *Game) restoreActor(s *exitScene, n *npc, state savedActor) error {
	if state.X < 0 || state.X >= worldXPx || state.Y < 0 || state.Y >= worldYPx || state.Facing < 0 || state.Facing >= 16 || state.Wait < 0 || state.Wait > 65535 || !g.validScenePC(s, n, state.PC) {
		return errors.New("invalid saved scene actor state")
	}

	n.actor.Frozen, n.wait = state.Frozen, state.Wait
	n.actor.X, n.actor.Y = state.X, state.Y
	n.data.PC, n.facing = state.PC, state.Facing
	n.setFrame()

	return nil
}

func (g *Game) restoreJournal(s *saveGame) error {
	if g.journal.status == nil || s.Status == nil || len(s.Status) != len(s.Quests) {
		return errors.New("invalid or missing journal")
	}

	for _, id := range s.Quests {
		status := s.Status[id]
		if _, ok := g.journal.quests[id]; !ok || status < 1 || status > 3 || g.journal.status[id] != 0 {
			return fmt.Errorf("invalid saved quest %d", id)
		}

		g.journal.status[id] = status
	}

	g.journal.entries = s.Quests

	g.journal.page = max(0, len(s.Quests)-1)
	if s.LatestQuest > 0 && s.LatestQuest <= len(s.Quests) {
		g.journal.page = s.LatestQuest - 1
	}

	g.journal.latest = g.journal.page

	return nil
}
