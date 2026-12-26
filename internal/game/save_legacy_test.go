// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"gotest.tools/v3/assert"

	"grono.dev/opendivine/internal/testutils"
)

func TestLegacySaveKeepsCompletedGreeting(t *testing.T) {
	t.Parallel()
	cfg := Config{GamedataDir: testutils.TestGameData(t), Class: "warm", Zoom: 1, Dir: -1, WalkFrame: -1, Slot: -1, PosX: 8064, PosY: 3904}
	path := filepath.Join(t.TempDir(), "legacy.json")
	g, err := New(cfg)
	assert.NilError(t, err)
	assert.NilError(t, g.save(path))
	data, err := os.ReadFile(path)
	assert.NilError(t, err)

	var old map[string]json.RawMessage
	assert.NilError(t, json.Unmarshal(data, &old))
	delete(old, "ActiveGoals")
	old["Greetings"] = json.RawMessage(`[]`)
	data, err = json.Marshal(old)
	assert.NilError(t, err)
	assert.NilError(t, os.WriteFile(path, data, 0o600))

	for range 2 {
		loaded, err := loadGame(cfg, path)
		assert.NilError(t, err)
		loaded.checkGreeting()
		assert.Assert(t, !loaded.talk.Active())
		assert.NilError(t, loaded.save(path))
	}
}
