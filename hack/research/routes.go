// SPDX-License-Identifier: GPL-3.0-only

//go:build linux

package main

import (
	"context"
	"fmt"
	"strings"
)

// Only replay inputs learned in this worker, on the same game. Never read
// executable actions from model text, archived sessions or checkpoint files.
type routeKey struct {
	game string
	to   *branch
}

type recording struct {
	input input
	after string
}

type route struct {
	before string
	steps  []recording
}

type traversal struct {
	player
	attempt *attempt
	steps   []recording
	game    string
	limit   int
}

// reach restores the parent first. A future game save at b can bypass that
// whole path, without changing either the scenario or the review protocol.
func (s *suiteRunner) reach(ctx context.Context, t *traversal, b *branch) error {
	if b == nil {
		return nil
	}

	if err := s.reach(ctx, t, b.parent); err != nil {
		return err
	}

	key := routeKey{t.game, b}
	start := len(t.steps)

	before := t.steps[start-1].after
	if r, ok := s.routes[key]; ok && t.attempt.Diverged == "" {
		if len(r.steps) >= t.limit-t.inputs {
			return fmt.Errorf("%s: insufficient setup budget", b.name)
		}

		match, err := r.replay(before, func(in input) (string, error) {
			if err := t.send(ctx, in); err != nil {
				return "", err
			}

			t.attempt.Replayed++

			return t.steps[len(t.steps)-1].after, nil
		})
		if err != nil {
			return err
		}

		if match {
			fmt.Printf("%s replay %s (%d inputs)\n", t.session, b.name, len(r.steps))
			return nil
		}

		// Never blindly send the rest of the route after a screen change.
		// Let the player reassess this desktop and relearn on a clean run.
		delete(s.routes, key)

		t.attempt.Diverged = b.name
		fmt.Printf("%s diverged at %s; returning control to player\n", t.session, b.name)
	}

	goal := strings.TrimRight(b.step, ", ") + " Stop with done as soon as this is visible, including if already there. Do not proceed further."
	if err := t.drive(ctx, s.server, s.model, goal, min(b.limit, t.limit-t.inputs)); err != nil {
		return fmt.Errorf("%s: %w", b.name, err)
	}

	if t.attempt.Diverged == "" && len(t.steps) > start {
		s.routes[key] = route{before, t.steps[start:]}
	}

	return nil
}

// Compare each new capture to the corresponding training frame, including
// the last. Allow minor animation and cursor motion. This detects drift, not
// semantic correctness; the leaf and its independent review still run live.
func (r route) replay(actual string, send func(input) (string, error)) (bool, error) {
	expected := r.before
	for i := 0; ; i++ {
		if actual != expected {
			change, err := changedPixels(actual, expected)
			if err != nil || change > 1 {
				return false, err
			}
		}

		if i == len(r.steps) {
			return true, nil
		}

		step := r.steps[i]

		frame, err := send(step.input)
		if err != nil {
			return false, err
		}

		actual, expected = frame, step.after
	}
}
