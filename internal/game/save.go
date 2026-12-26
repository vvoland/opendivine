// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"

	"grono.dev/opendivine/pkg/assets/dialogue"
)

// OpenDivine's own format. Never open an original game save for writing.
type saveGame struct {
	Version           int
	Class             string
	Region, Direction int
	X, Y              float64
	Items             []int
	Taken, Doors      []placement
	Dialogue          dialogue.Progress
	Greetings         []string // pending region names in older saves
	ActiveGoals       []uint32
	Quests            []uint32
	Status            map[uint32]uint32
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

	if g.talk.Active() || g.mover.Moving() || g.hasDest {
		return errors.New("finish moving or talking first")
	}

	saved := saveGame{
		Version: 1, Class: g.cfg.Class, Region: g.region, Direction: g.player.Dir,
		X: g.player.X, Y: g.player.Y, Items: g.bag.items,
		Taken: slices.Collect(maps.Keys(g.bag.taken)), Doors: slices.Collect(maps.Keys(g.changedDoors)),
		Dialogue: g.talk.Progress(), ActiveGoals: slices.Sorted(maps.Keys(g.talk.entries.active)),
		Quests: g.journal.entries, Status: g.journal.status,
	}
	// An empty list means no remaining goals or greetings, unlike null.
	if saved.ActiveGoals == nil {
		saved.ActiveGoals = []uint32{}
	}

	if g.talk.entries.legacy {
		saved.Greetings = slices.Sorted(maps.Keys(g.talk.entries.regions))
		if saved.Greetings == nil {
			saved.Greetings = []string{}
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

	var saved saveGame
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
	g.bag.taken = make(map[placement]bool)

	g.changedDoors = make(map[placement]bool)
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

	for _, id := range s.Items {
		if id < 0 || id >= len(g.catalog.Entries) {
			return errors.New("invalid saved item")
		}
	}

	g.bag.items = s.Items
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

	if s.ActiveGoals != nil {
		for id := range e.active {
			if !slices.Contains(s.ActiveGoals, id) {
				delete(e.active, id)
			}
		}
	}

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

	return nil
}
