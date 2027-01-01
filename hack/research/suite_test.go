// SPDX-License-Identifier: GPL-3.0-only

//go:build linux

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gotest.tools/v3/assert"
)

func TestResumeReviewWithoutReplayingGames(t *testing.T) {
	t.Chdir(t.TempDir())
	dir := t.TempDir()
	game := filepath.Join(t.TempDir(), "game")
	assert.NilError(t, os.WriteFile(game, []byte("build A"), 0o700))

	goal := scenarios()[0]
	seed := suiteRunner{dir: dir, model: "test", binary: filepath.Join(t.TempDir(), "snapshot")}
	assert.NilError(t, seed.prepare(game, []scenario{goal}))

	var a attempt
	assert.NilError(t, seed.archive(screenshot(t, 0), &a))
	assert.NilError(t, seed.archive(screenshot(t, 255), &a))

	pair := comparison{Scenario: goal, Round: 1, Wine: &a, Native: &a}
	assert.NilError(t, saveJSON(filepath.Join(dir, "01-"+goal.ID+".json"), pair))

	srv := modelServer(t, `{"contrast":"similar","evidence":"Both turned white."}`)
	resume := suiteRunner{dir: dir, model: "test", server: srv}
	assert.NilError(t, resume.run(game, goal.ID, 1, time.Minute))

	report := filepath.Join(dir, "report")
	page, err := os.ReadFile(filepath.Join(report, "index.html"))
	assert.NilError(t, err)
	assert.Assert(t, strings.Contains(string(page), "status.json"))
	assert.Assert(t, !strings.Contains(string(page), "visual-run/"))

	data, err := os.ReadFile(filepath.Join(report, "status.json"))
	assert.NilError(t, err)

	var status dashboard
	assert.NilError(t, json.Unmarshal(data, &status))
	assert.Equal(t, status.Completed, 1)
	assert.Equal(t, status.Runs[0].Verdict, "similar")
	assert.DeepEqual(t, status.Runs[0].Wine.Frames, a.Frames)
	assert.DeepEqual(t, status.Runs[0].Native.Frames, a.Frames)

	for _, name := range a.Frames {
		_, err := os.Stat(filepath.Join(report, name))
		assert.NilError(t, err)
	}

	assert.NilError(t, os.WriteFile(game, []byte("build B"), 0o700))

	other := suiteRunner{dir: dir, model: "test", server: srv}
	assert.ErrorContains(t, other.run(game, goal.ID, 1, time.Minute), "choose a new -suite")
}
