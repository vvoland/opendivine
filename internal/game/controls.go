// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// Negative action IDs are assigned by the engine, not by keylist order.
const (
	statusKey    = -10
	inventoryKey = -11
	pauseKey     = -14
	combatKey    = -20
	equipmentKey = -22
	journalKey   = -24
	runKey       = -30
	quickLoadKey = -31
	quickSaveKey = -32
)

type controls map[int]shortcut

type shortcut struct {
	key              ebiten.Key
	ctrl, shift, alt bool
}

func loadControls(dir string) controls {
	data, err := os.ReadFile(filepath.Join(dir, "keylist.txt"))
	if err != nil {
		// Use shipped bindings only when the file is unavailable. A missing
		// or disabled action in the player's file stays unbound.
		return controls{statusKey: {key: ebiten.KeyT}, inventoryKey: {key: ebiten.KeyI}, equipmentKey: {key: ebiten.KeyB}, pauseKey: {key: ebiten.KeySpace}, combatKey: {key: ebiten.KeyC}, journalKey: {key: ebiten.KeyQ}, runKey: {key: ebiten.KeyR}, quickLoadKey: {key: ebiten.KeyL, ctrl: true}, quickSaveKey: {key: ebiten.KeyS, ctrl: true}}
	}

	return parseControls(string(data))
}

func (keys controls) pressed(action int) bool {
	k, ok := keys[action]
	if !ok {
		return false
	}

	return inpututil.IsKeyJustPressed(k.key) &&
		ebiten.IsKeyPressed(ebiten.KeyControl) == k.ctrl &&
		ebiten.IsKeyPressed(ebiten.KeyShift) == k.shift &&
		ebiten.IsKeyPressed(ebiten.KeyAlt) == k.alt
}

// keylist.txt has a variable number of modifier words followed by the
// virtual key and character. A character overrides the virtual key.
func parseControls(text string) controls {
	keys := make(controls)

lines:
	for line := range strings.SplitSeq(text, "\n") {
		line, _, _ = strings.Cut(line, "#")

		fields := strings.Fields(strings.ToLower(line))
		if len(fields) < 4 {
			continue
		}

		action, err := strconv.Atoi(fields[0])
		if err != nil || action >= 0 {
			continue
		}

		var k shortcut

		for _, flag := range fields[1 : len(fields)-2] {
			switch flag {
			case "ctrl":
				k.ctrl = true
			case "shift":
				k.shift = true
			case "alt":
				k.alt = true
			case "-":
			default:
				continue lines
			}
		}

		name := fields[len(fields)-1]
		if name == "-" {
			name = fields[len(fields)-2]
		}

		if name != "-" && k.key.UnmarshalText([]byte(name)) == nil {
			keys[action] = k
		}
	}

	return keys
}
