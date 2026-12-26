// SPDX-License-Identifier: GPL-3.0-only

//go:build gamedata

package story

import (
	"os"
	"testing"

	"gotest.tools/v3/assert"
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
}
