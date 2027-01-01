// SPDX-License-Identifier: GPL-3.0-only

// Package gamedata resolves the path to a Divine Divinity install.
package gamedata

import (
	"bufio"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
)

// canaryFiles are the files that must exist for a directory to be a usable
// Divine Divinity install.
var canaryFiles = []string{
	"main/startup/data.000",
	"static/objects.000",
	"static/imagelists/CPackedi.0c",
	"static/imagelists/CPackedb.0c",
}

// Validate reports nil if path looks like a Divine Divinity install, or an
// error naming the first missing canary file.
func Validate(path string) error {
	// If the path doesn't exist at all, no need to check every canary file.
	if _, err := os.Stat(path); err != nil {
		return err
	}

	for _, f := range canaryFiles {
		full := filepath.Join(path, f)

		info, err := os.Stat(full)
		if err != nil {
			return err
		}

		if !info.Mode().IsRegular() {
			return fmt.Errorf("not a file: %s", full)
		}
	}

	return nil
}

// Candidates returns paths to try when auto-detecting an install.
func Candidates() []string {
	var cands []string
	if env := os.Getenv("OPENDIVINE_GAMEDATA"); env != "" {
		cands = append(cands, env)
	}

	cands = append(cands, "gamedata") // dev shortcut

	steam, gog := storePaths()
	for _, root := range steam {
		const game = "steamapps/common/divine_divinity"

		cands = append(cands, filepath.Join(root, game))
		for _, library := range steamLibraries(root) {
			cands = append(cands, filepath.Join(library, game))
		}
	}

	return append(cands, gog...)
}

// Steam stores additional library roots in quoted path fields, escaping
// backslashes on Windows. The primary library is also listed there.
func steamLibraries(root string) []string {
	f, err := os.Open(filepath.Join(root, "steamapps", "libraryfolders.vdf"))
	if err != nil {
		return nil
	}
	defer f.Close()

	var libraries []string

	for s := bufio.NewScanner(f); s.Scan(); {
		value, ok := strings.CutPrefix(strings.TrimSpace(s.Text()), `"path"`)
		if !ok {
			continue
		}

		value, ok = strings.CutPrefix(strings.TrimSpace(value), `"`)
		if !ok {
			continue
		}

		path, _, ok := strings.Cut(value, `"`)

		path = strings.ReplaceAll(path, `\\`, `\`)
		if ok && filepath.IsAbs(path) && filepath.Clean(path) != root {
			libraries = append(libraries, path)
		}
	}

	return libraries
}

// Resolve picks an install directory, validating canary files.
// If explicit is non-empty it's the only candidate (user opted in).
// Otherwise the auto-detect chain runs.
func Resolve(explicit string) (path string, err error) {
	var candidates []string
	if explicit != "" {
		candidates = []string{explicit}
	} else {
		candidates = Candidates()
	}

	failure := &NotFound{Explicit: explicit != "", Checked: len(candidates)}
	for _, c := range candidates {
		err := Validate(c)
		if err == nil {
			return c, nil
		}
		// Only include known relative filenames in a public report, never
		// the raw filesystem error, which may contain a player's name.
		if errors.Is(err, os.ErrPermission) {
			failure.Reason = "Permission denied while reading game files."
		} else if pe, ok := errors.AsType[*os.PathError](err); ok && errors.Is(err, os.ErrNotExist) {
			for _, file := range canaryFiles {
				if pe.Path == filepath.Join(c, file) {
					failure.Reason = "Missing file: " + file
					break
				}
			}
		} else {
			failure.Reason = "Could not read the game files."
		}
	}

	for _, c := range candidates {
		log.Println("Tried:", c)
	}

	if failure.Reason == "" {
		failure.Reason = "None of the game folders were found."
		if failure.Explicit {
			failure.Reason = "The folder you specified does not exist."
		}
	}

	return "", failure
}
