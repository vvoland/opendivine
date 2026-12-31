// SPDX-License-Identifier: GPL-3.0-only

package gamedata

import (
	"os"
	"path/filepath"

	"golang.org/x/sys/windows/registry"
)

func storePaths() (steam, gog []string) {
	if path := registeredPath(registry.CURRENT_USER, `Software\Valve\Steam`, "SteamPath"); path != "" {
		steam = append(steam, path)
	}

	// 1207658805 is Divine Divinity's GOG product ID.
	if path := registeredPath(registry.LOCAL_MACHINE, `SOFTWARE\GOG.com\Games\1207658805`, "path"); path != "" {
		gog = append(gog, path)
	}

	for _, env := range []string{"ProgramFiles(x86)", "ProgramFiles"} {
		if dir := os.Getenv(env); dir != "" {
			steam = append(steam, filepath.Join(dir, "Steam"))
			gog = append(gog, filepath.Join(dir, `GOG Galaxy\Games\Divine Divinity`))
		}
	}

	return steam, append(gog, `C:\GOG Games\Divine Divinity`)
}

func registeredPath(root registry.Key, key, name string) string {
	k, err := registry.OpenKey(root, key, registry.QUERY_VALUE|registry.WOW64_32KEY)
	if err != nil {
		return ""
	}
	defer k.Close()

	path, _, err := k.GetStringValue(name)
	if err != nil || !filepath.IsAbs(path) {
		return ""
	}

	return filepath.Clean(path)
}
