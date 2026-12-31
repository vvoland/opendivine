// SPDX-License-Identifier: GPL-3.0-only

package gamedata

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"gotest.tools/v3/assert"
)

func TestResolveSecondarySteamLibrary(t *testing.T) {
	home := t.TempDir()
	t.Chdir(home)
	t.Setenv("HOME", home)
	t.Setenv("OPENDIVINE_GAMEDATA", "")

	steam := filepath.Join(home, ".var/app/com.valvesoftware.Steam/.local/share/Steam/steamapps")
	assert.NilError(t, os.MkdirAll(steam, 0o755))

	library := filepath.Join(home, "Other Drive", "Steam Library")
	folders := fmt.Sprintf(`"libraryfolders"
{
	"1"
	{
		"path"  "%s"
		"apps" { "214170" "1" }
	}
}`, library)
	assert.NilError(t, os.WriteFile(filepath.Join(steam, "libraryfolders.vdf"), []byte(folders), 0o644))

	install := filepath.Join(library, "steamapps/common/divine_divinity")
	for _, name := range canaryFiles {
		path := filepath.Join(install, name)
		assert.NilError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		assert.NilError(t, os.WriteFile(path, nil, 0o644))
	}

	got, err := Resolve("")
	assert.NilError(t, err)
	assert.Equal(t, got, install)

	// An explicit path must never silently launch a different installation.
	_, err = Resolve(home)
	assert.Assert(t, err != nil)
}
