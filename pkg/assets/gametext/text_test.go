// SPDX-License-Identifier: GPL-3.0-only

package gametext

import (
	"os"
	"path/filepath"
	"testing"

	"gotest.tools/v3/assert"
	"grono.dev/opendivine/internal/testutils"
)

func TestStatusLabels(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile(filepath.Join(testutils.TestGameData(t), "localizations/english/text.cmp"))
	assert.NilError(t, err)
	labels, err := UI(data)
	assert.NilError(t, err)
	// Next Level is record 187, but the plate references it by ID 232.
	assert.Equal(t, labels[232], "Next Level %d")
	assert.Equal(t, labels[241], "Fire Resistance %d")
	assert.Equal(t, labels[242], "Poison Resistance %d")
}
