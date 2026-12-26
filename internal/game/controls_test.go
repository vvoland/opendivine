// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"gotest.tools/v3/assert"
)

func TestConfiguredShortcuts(t *testing.T) {
	t.Parallel()

	keys := parseControls("-24 - Q j # character overrides key\n-31 ctrl L -\n-32 ctrl shift S -\n-14 - - -")
	assert.Equal(t, keys[journalKey], shortcut{key: ebiten.KeyJ})
	assert.Equal(t, keys[quickLoadKey], shortcut{key: ebiten.KeyL, ctrl: true})
	assert.Equal(t, keys[quickSaveKey], shortcut{key: ebiten.KeyS, ctrl: true, shift: true})
	_, bound := keys[pauseKey]
	assert.Assert(t, !bound)
}
