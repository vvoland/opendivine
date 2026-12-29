// SPDX-License-Identifier: GPL-3.0-only

package osiris

import (
	"bufio"
	"os"
	"path/filepath"
	"testing"

	"gotest.tools/v3/assert"

	"grono.dev/opendivine/internal/testutils"
	"grono.dev/opendivine/pkg/assets/story"
)

func TestDirectGreeting(t *testing.T) {
	t.Parallel()
	f, err := os.Open(filepath.Join(testutils.TestGameData(t), "main/startup/story.000"))
	assert.NilError(t, err)

	defer f.Close()

	s, err := story.Decode(bufio.NewReader(f))
	assert.NilError(t, err)

	var goal uint32

	for _, g := range s.Goals {
		if g.Name == "Joram" {
			goal = g.ID
		}
	}

	assert.Assert(t, goal != 0)

	r := NewRuntime(s)

	var calls []string

	r.Call = func(name string, args []story.Value) {
		if name == "Freeze" || name == "StartDialog" || name == "Unfreeze" {
			calls = append(calls, name, args[0].Text)
		}
	}

	// World IDs come from actor placements and the region table, not node IDs.
	hero, _ := r.Lookup(story.SymbolNPC, 0)
	other, _ := r.Lookup(story.SymbolNPC, 3)
	house, _ := r.Lookup(story.SymbolRegion, 13)
	table, _ := r.Lookup(story.SymbolRegion, 29)
	assert.NilError(t, r.Emit("NpcEntersRegion", hero, house))
	assert.NilError(t, r.Emit("NpcEntersRegion", other, table))
	delete(r.Active, goal)
	assert.NilError(t, r.Emit("NpcEntersRegion", hero, table))
	assert.Equal(t, len(calls), 0)

	r.Active[goal] = true
	assert.NilError(t, r.Emit("NpcEntersRegion", hero, table))
	assert.DeepEqual(t, calls, []string{"Freeze", "NPC_Hero", "StartDialog", "NPC_Joram"})

	dialog, _ := r.Lookup(story.SymbolDialog, 159)
	assert.Assert(t, r.Emit("DialogEnds", dialog, table, hero) != nil)
	assert.Assert(t, r.Active[goal])
	assert.NilError(t, r.Emit("DialogEnds", dialog, other, hero))
	assert.Assert(t, !r.Active[goal])
	assert.DeepEqual(t, calls[4:], []string{"Unfreeze", "NPC_Hero"})
}
