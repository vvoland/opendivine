// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"os"
	"path/filepath"
	"testing"

	"gotest.tools/v3/assert"
)

func TestInstalledLanguage(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	lang := filepath.Join(root, "localizations", "francais")
	data := filepath.Join(root, "dat", "Francais")

	assert.NilError(t, os.MkdirAll(lang, 0o755))
	assert.NilError(t, os.MkdirAll(data, 0o755))
	assert.NilError(t, os.WriteFile(filepath.Join(lang, "text.cmp"), nil, 0o600))
	assert.Equal(t, localizationDir(root), lang)
	assert.Equal(t, itemGeneratorPath(root), filepath.Join(data, "itemgen.cmp"))
}

func TestDialogueAccents(t *testing.T) {
	t.Parallel()

	var f plateFont

	f.glyphs['é'].Advance = 4
	assert.Equal(t, f.width("éé"), 8)
	assert.DeepEqual(t, f.wrap("éé", 4), []string{"é", "é"})
}
