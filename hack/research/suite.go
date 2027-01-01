// SPDX-License-Identifier: GPL-3.0-only

//go:build linux

package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"
)

//go:embed report.html
var reportPage []byte

type attempt struct {
	Session  string
	Frames   []string
	Error    string
	Replayed int    `json:",omitempty"`
	Diverged string `json:",omitempty"`
}

type comparison struct {
	Scenario          scenario
	Round             int
	Wine, Native      *attempt
	Verdict, Evidence string
	PixelChange       float64
}

type dashboard struct {
	Model, SHA256                                string
	State, Game, Updated, Deadline               string
	Total, Completed, Failed, Unclear, Different int
	Runs                                         []comparison
	Routes                                       map[string][]string
}

type suiteRunner struct {
	dir, report, binary string
	server, model       string
	status              dashboard
	routes              map[routeKey]route
}

func publish(path string, data []byte) error {
	if err := os.WriteFile(path+".part", data, 0o644); err != nil {
		return err
	}

	return os.Rename(path+".part", path)
}

func saveJSON(path string, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}

	return publish(path, data)
}

func (s *suiteRunner) update(state, game string) error {
	s.status.State = state
	s.status.Game = game
	s.status.Updated = time.Now().UTC().Format(time.RFC3339)

	return saveJSON(filepath.Join(s.report, "status.json"), s.status)
}

func checkSpace(dir string) error {
	for _, path := range []string{dir, "/tmp"} {
		var stat syscall.Statfs_t
		if err := syscall.Statfs(path, &stat); err != nil {
			return err
		}

		if stat.Bavail*uint64(stat.Bsize) < 6<<30 {
			return fmt.Errorf("less than 6 GiB free on %s", path)
		}
	}

	return nil
}

// Pin the queue and build before reading any checkpoints. Do not mix results
// when the binary in a separate worktree gets rebuilt between invocations.
func (s *suiteRunner) prepare(game string, queue []scenario) error {
	data, err := os.ReadFile(game)
	if err != nil {
		return err
	}

	s.status.Model = s.model
	s.status.SHA256 = fmt.Sprintf("%x", sha256.Sum256(data))

	manifest, err := json.MarshalIndent(struct {
		Model, SHA256 string
		Queue         []scenario
	}{s.model, s.status.SHA256, queue}, "", "  ")
	if err != nil {
		return err
	}

	path := filepath.Join(s.dir, "manifest.json")

	previous, err := os.ReadFile(path)
	switch {
	case errors.Is(err, os.ErrNotExist):
		entries, err := os.ReadDir(s.dir)
		if err != nil {
			return err
		}

		if len(entries) != 0 {
			return fmt.Errorf("expected an empty suite directory: %s", s.dir)
		}

		if err := publish(path, manifest); err != nil {
			return err
		}
	case err != nil:
		return err
	case !bytes.Equal(previous, manifest):
		return errors.New("binary, model or scenarios changed; choose a new -suite directory")
	}

	// Run these exact bytes for each pair, even during a concurrent rebuild.
	if err := os.WriteFile(s.binary, data, 0o700); err != nil {
		return err
	}

	s.report = filepath.Join(s.dir, "report")
	if err := os.MkdirAll(s.report, 0o755); err != nil {
		return err
	}

	return publish(filepath.Join(s.report, "index.html"), reportPage)
}

func (s *suiteRunner) run(game, id string, rounds int, budget time.Duration) error {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	deadline := time.Now().Add(budget)

	ctx, stop := context.WithDeadline(ctx, deadline)
	defer stop()

	var queue []scenario

	for _, goal := range scenarios() {
		if id == "" || id == goal.ID {
			queue = append(queue, goal)
		}
	}

	if len(queue) == 0 {
		return fmt.Errorf("unknown scenario %q; see -list", id)
	}

	if err := os.MkdirAll(s.dir, 0o700); err != nil {
		return err
	}

	lock, err := os.Open(s.dir)
	if err != nil {
		return err
	}
	defer lock.Close()

	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return err
	}

	work, err := os.MkdirTemp("", "visual-playtest-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)

	s.binary = filepath.Join(work, "game")
	if err := s.prepare(game, queue); err != nil {
		return err
	}

	s.routes = make(map[routeKey]route)
	s.status.Routes = make(map[string][]string)

	for _, goal := range queue {
		for b := goal.start; b != nil; b = b.parent {
			s.status.Routes[goal.ID] = append([]string{b.name}, s.status.Routes[goal.ID]...)
		}
	}

	s.status.Total = len(queue)
	s.status.Deadline = deadline.UTC().Format(time.RFC3339)

	fmt.Printf("%s pid=%d scenarios=%d deadline=%s\n", s.dir, os.Getpid(), len(queue), s.status.Deadline)
	defer func() {
		if err := s.update("Stopped", ""); err != nil {
			fmt.Println(err)
		}

		fmt.Printf("%s stopped at %d pairs\n", time.Now().UTC().Format(time.RFC3339), s.status.Completed)
	}()

	// Repeat to test reproducibility. Once three comparable observations agree,
	// spend the remaining budget on disagreements and unresolved objectives.
	stable := make(map[string]int)
	last := make(map[string]string)
	failures := 0

	for round := 1; round <= rounds; round++ {
		for _, goal := range queue {
			if stable[goal.ID] >= 3 {
				continue
			}

			if ctx.Err() != nil {
				return nil
			}

			path := filepath.Join(s.dir, fmt.Sprintf("%02d-%s.json", round, goal.ID))
			pair := comparison{Scenario: goal, Round: round}

			data, err := os.ReadFile(path)
			if err == nil {
				if err := json.Unmarshal(data, &pair); err != nil {
					return err
				}

				if pair.Scenario != goal || pair.Round != round || (pair.Verdict != "" && (pair.Wine == nil || pair.Native == nil)) {
					return fmt.Errorf("stale checkpoint: %s", path)
				}
			} else if !errors.Is(err, os.ErrNotExist) {
				return err
			}

			s.status.Runs = append(s.status.Runs, pair)
			current := &s.status.Runs[len(s.status.Runs)-1]

			// A failed review can be retried on resume without replaying either game.
			cached := current.Verdict != ""
			if current.Verdict == "failed" && current.Wine.Error == "" && current.Native.Error == "" {
				cached = false
			}

			if !cached {
				if err := s.runPair(ctx, current, path); err != nil {
					if ctx.Err() != nil {
						return nil
					}

					return err
				}

				fmt.Printf("%s %02d %s %s\n", time.Now().UTC().Format(time.RFC3339), round, goal.ID, current.Verdict)
			}

			s.status.Completed++

			switch current.Verdict {
			case "failed":
				s.status.Failed++
			case "unclear":
				s.status.Unclear++
			case "different":
				s.status.Different++
			}

			if last[goal.ID] != current.Verdict {
				stable[goal.ID] = 0
			}

			last[goal.ID] = current.Verdict
			if current.Verdict == "different" || current.Verdict == "similar" {
				stable[goal.ID]++
			}

			if !cached {
				if current.Verdict == "failed" {
					failures++
				} else {
					failures = 0
				}

				if failures >= 3 {
					if err := s.update("Backing off after failed attempts", ""); err != nil {
						return err
					}

					select {
					case <-ctx.Done():
						return nil
					case <-time.After(time.Minute):
					}
				}
			}
		}
	}

	return nil
}

func (s *suiteRunner) runPair(ctx context.Context, p *comparison, path string) error {
	for _, game := range []string{"Wine", "OpenDivine"} {
		a := &p.Wine
		if game == "OpenDivine" {
			a = &p.Native
		}

		if *a != nil {
			continue
		}

		if err := checkSpace(s.dir); err != nil {
			return err
		}

		if err := s.update("Starting", game); err != nil {
			return err
		}

		if ctx.Err() != nil {
			return ctx.Err()
		}

		*a = &attempt{}
		if err := s.play(ctx, p.Scenario, game, *a); err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}

			(*a).Error = err.Error()
			fmt.Println(game, err)
		}

		if err := saveJSON(path, p); err != nil {
			return err
		}
	}

	if err := s.update("Checking screenshots", ""); err != nil {
		return err
	}

	if err := s.compare(ctx, p); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		p.Verdict = "failed"

		p.Evidence = err.Error()
	}

	return saveJSON(path, p)
}

func (s *suiteRunner) play(ctx context.Context, goal scenario, game string, a *attempt) error {
	ctx, stop := context.WithTimeout(ctx, 5*time.Minute)
	defer stop()

	var err error
	if game == "Wine" {
		a.Session, err = reference("start")
	} else {
		a.Session, err = reference("native", s.binary)
	}

	if err != nil {
		return err
	}

	archived := make(map[string]bool)

	defer func() {
		if _, err := reference("stop", a.Session); err != nil {
			fmt.Println(err)
		}

		for frame := range archived {
			if err := os.Remove(frame); err != nil {
				fmt.Println(err)
			}
		}
	}()

	t := traversal{attempt: a, game: game, limit: goal.Limit}
	t.session = a.Session
	t.frame = filepath.Join(a.Session, "0001.png")

	t.capture = func(frame string, in input) error {
		if err := s.archive(frame, a); err != nil {
			return err
		}

		archived[frame] = true

		path := filepath.Join(s.report, a.Frames[len(a.Frames)-1])
		t.steps = append(t.steps, recording{in, path})

		return s.update("Playing", game)
	}
	if err := t.capture(t.frame, input{}); err != nil {
		return err
	}

	if err := s.reach(ctx, &t, goal.start); err != nil {
		return err
	}

	prefix := goal.start.prefix()

	return t.drive(ctx, s.server, s.model, "Setup already completed (do not repeat): "+prefix+"Now ONLY: "+goal.Goal[len(prefix):], goal.Limit-t.inputs)
}
