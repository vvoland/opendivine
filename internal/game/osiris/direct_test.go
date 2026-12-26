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

	n := NewNetwork()
	enabled := true
	active := func(id uint32) bool { return enabled && id == goal }

	var calls []string

	deliver := func(id uint32, actions []story.Action) {
		assert.Equal(t, id, goal)

		for _, a := range actions {
			calls = append(calls, a.Name, a.Arguments[0].Value.Text)
		}
	}
	h, err := n.BindDirect(s, "NpcEntersRegion", []Type{TypeNPC, TypeRegion}, active, deliver)
	assert.NilError(t, err)

	// World IDs come from actor placements and the region table, not node IDs.
	hero := testValue(t, TypeNPC, 0)
	other := testValue(t, TypeNPC, 3)
	house := testValue(t, TypeRegion, 13)
	table := testValue(t, TypeRegion, 29)
	assert.NilError(t, n.AssertEvent(h, Tuple{hero, house}))
	assert.NilError(t, n.AssertEvent(h, Tuple{other, table}))

	enabled = false

	assert.NilError(t, n.AssertEvent(h, Tuple{hero, table}))
	assert.Equal(t, len(calls), 0)

	enabled = true

	assert.NilError(t, n.AssertEvent(h, Tuple{hero, table}))
	assert.DeepEqual(t, calls, []string{"Hold", "NPC_Hero", "SetAndStartDialog", "NPC_Joram"})

	var end []story.Action

	ended, err := n.BindDirect(s, "DialogEnds", []Type{TypeDialog, TypeNPC, TypeNPC}, active, func(_ uint32, actions []story.Action) {
		end = append(end, actions...)
	})
	assert.NilError(t, err)
	dialog := testValue(t, TypeDialog, 159)
	assert.NilError(t, n.AssertEvent(ended, Tuple{dialog, table, hero}))
	assert.Equal(t, len(end), 0)
	assert.NilError(t, n.AssertEvent(ended, Tuple{dialog, other, hero}))
	assert.Equal(t, len(end), 3)
	assert.Equal(t, end[0].Name, "EnableDefaultBehavior")
	assert.Equal(t, end[1].Name, "Hold")
	assert.Equal(t, end[1].Arguments[1].Value.Bits, uint32(0))
	assert.Equal(t, end[2].Goal, int32(goal))
}
