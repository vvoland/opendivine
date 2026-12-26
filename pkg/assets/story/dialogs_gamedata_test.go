// SPDX-License-Identifier: GPL-3.0-only

//go:build gamedata

package story

import (
	"os"
	"testing"

	"gotest.tools/v3/assert"

	"grono.dev/opendivine/pkg/assets/soundcmp"
)

func TestDefaultDialogs(t *testing.T) {
	t.Parallel()

	data, err := os.ReadFile("../../../gamedata/main/startup/story.000")
	assert.NilError(t, err)

	bindings, err := DefaultDialogs(data)
	assert.NilError(t, err)
	assert.Equal(t, len(bindings.Defaults), 388)
	assert.Equal(t, bindings.Defaults["Joram"], uint32(159)) // DIALOG_Yoram
	assert.Equal(t, bindings.Defaults["George"], uint32(53))
	assert.Assert(t, bindings.TransferOnClear)

	for _, class := range []uint32{3216, 3217, 3218} {
		assert.DeepEqual(t, bindings.Carry[class], []uint32{203})
	}

	assert.Equal(t, len(bindings.Quests), 388)
	assert.Equal(t, bindings.Quests[1], QuestRule{Quest: 2, Event: 6066, Value: 1, Status: 1})

	f, err := os.Open("../../../gamedata/dat/global.cmp")
	assert.NilError(t, err)

	defer f.Close()

	archive, err := soundcmp.Open(f)
	assert.NilError(t, err)
	data, err = archive.Read("dat/english/diary_quests.txt")
	assert.NilError(t, err)
	quests, err := DecodeQuests(data)
	assert.NilError(t, err)
	assert.Equal(t, len(quests), 196)
	assert.Equal(t, quests[2].Title, "Restore Mardaneus' sanity.")
}
