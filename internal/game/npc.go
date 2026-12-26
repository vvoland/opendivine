// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"log"
	"os"
	"path/filepath"

	"github.com/hajimehoshi/ebiten/v2"

	"grono.dev/opendivine/internal/game/character"
	"grono.dev/opendivine/pkg/assets/agentclass"
	"grono.dev/opendivine/pkg/assets/apacked"
)

type npc struct {
	name  string
	actor *character.Character
}

func loadNPCs(dir string) (map[int][]npc, error) {
	data, err := os.ReadFile(filepath.Join(dir, "main", "startup", "data.000"))
	if err != nil {
		return nil, err
	}

	placements, err := agentclass.ReadNPCs(data)
	if err != nil {
		return nil, err
	}

	base := filepath.Join(dir, "static", "imagelists")

	index, err := os.ReadFile(filepath.Join(base, "apackedi.0"))
	if err != nil {
		return nil, err
	}

	frames, err := os.ReadFile(filepath.Join(base, "apackedb.0"))
	if err != nil {
		return nil, err
	}

	animations, err := apacked.Decode(index, frames)
	if err != nil {
		return nil, err
	}

	bank, err := openImagelist(dir, 1)
	if err != nil {
		return nil, err
	}

	images := make(map[int32]*ebiten.Image)
	worlds := make(map[int][]npc)

	for _, p := range placements {
		frame, ok := animations.Frame(p.Idle, 0)
		if !ok || frame.ImageBank != 1 || frame.ImageIndex < 0 {
			continue
		}

		img := images[frame.ImageIndex]
		if img == nil {
			cell, err := bank.DecodeCell(int(frame.ImageIndex))
			if err != nil {
				log.Printf("NPC %q: image %d: %v", p.Name, frame.ImageIndex, err)
				continue
			}

			img = ebitenImageFromObject(cell)
			images[frame.ImageIndex] = img
		}

		// Startup agents are on 32px grid lines. The corresponding foot
		// positions in location.000 lie half a cell farther down.
		const footOffset = 16

		w, h := img.Bounds().Dx(), img.Bounds().Dy()
		actor := &character.Character{
			X: float64(p.X), Y: float64(p.Y + footOffset),
			ClassAnchorX: w / 2, ClassAnchorY: h - 3,
			CompMaxHeight: h, StandingSprite: img,
		}
		worlds[p.Region] = append(worlds[p.Region], npc{name: p.Name, actor: actor})
	}

	return worlds, nil
}
