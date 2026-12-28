// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"os"
	"path/filepath"
	"strings"
)

// Prefer English on multi-language installs until there is a language
// selector. Keep all resources in the same locale, including itemgen.cmp
// whose directory casing may differ on a case-sensitive filesystem.
func localizationDir(dir string) string {
	root := filepath.Join(dir, "localizations")
	entries, _ := os.ReadDir(root)

	var first string

	for _, entry := range entries {
		path := filepath.Join(root, entry.Name())
		if _, err := os.Stat(filepath.Join(path, "text.cmp")); err != nil {
			continue
		}

		if strings.EqualFold(entry.Name(), "english") {
			return path
		}

		if first == "" {
			first = path
		}
	}

	if first != "" {
		return first
	}

	return filepath.Join(root, "english")
}

func itemGeneratorPath(dir string) string {
	name := filepath.Base(localizationDir(dir))
	root := filepath.Join(dir, "dat")

	entries, _ := os.ReadDir(root)
	for _, entry := range entries {
		if strings.EqualFold(entry.Name(), name) {
			return filepath.Join(root, entry.Name(), "itemgen.cmp")
		}
	}

	return filepath.Join(root, name, "itemgen.cmp")
}
