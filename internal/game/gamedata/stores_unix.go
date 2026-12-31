// SPDX-License-Identifier: GPL-3.0-only

//go:build !windows

package gamedata

import (
	"os"
	"path/filepath"
	"runtime"
)

func storePaths() (steam, gog []string) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, nil
	}

	switch runtime.GOOS {
	case "linux":
		steam = []string{
			filepath.Join(home, ".steam/steam"),
			filepath.Join(home, ".local/share/Steam"),
			filepath.Join(home, ".var/app/com.valvesoftware.Steam/.local/share/Steam"),
		}
	case "darwin":
		steam = []string{filepath.Join(home, "Library/Application Support/Steam")}
	}

	return steam, []string{filepath.Join(home, "GOG Games/Divine Divinity")}
}
