// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"image"
	"log"
	"math"
	"os"
	"path/filepath"

	"github.com/hajimehoshi/ebiten/v2"

	"grono.dev/opendivine/internal/game/character"
	"grono.dev/opendivine/internal/game/mover"
	"grono.dev/opendivine/pkg/assets/agentclass"
	"grono.dev/opendivine/pkg/assets/apacked"
	"grono.dev/opendivine/pkg/assets/cpacked"
)

type npc struct {
	name       string
	actor      *character.Character
	data       *agentclass.NPC
	sprites    *npcSprites
	facing     int // 0..15, north through west, south and east
	wait       int
	walk       *mover.Mover
	storyFrame string
	route      []image.Point
	scripted   bool
}

type npcSprites struct {
	frames     map[string]int
	animations *apacked.File
	bank       *cpacked.Reader
	images     map[int32]*ebiten.Image
}

func loadNPCs(dir string, hero *npc) (map[int][]npc, error) {
	data, err := os.ReadFile(filepath.Join(dir, "main", "startup", "data.000"))
	if err != nil {
		return nil, err
	}

	var player agentclass.NPC

	placements, err := agentclass.ReadAgentsWithHero(data, &player)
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

	sprites := &npcSprites{animations: animations, bank: bank, images: make(map[int32]*ebiten.Image)}
	if sprites.frames, err = agentclass.ScriptFrames(data); err != nil {
		log.Printf("NPC frame names: %v", err)
	}

	worlds := make(map[int][]npc)

	if hero != nil {
		*hero = npc{name: player.Name, data: &player, sprites: sprites}
	}

	for i := range placements {
		p := &placements[i]
		// Startup agents are on 32px grid lines. The corresponding foot
		// positions in location.000 lie half a cell farther down.
		const footOffset = 16

		actor := &character.Character{X: float64(p.X), Y: float64(p.Y + footOffset)}
		n := npc{name: p.Name, actor: actor, data: p, sprites: sprites, facing: 8}
		n.setFrame()

		if actor.StandingSprite != nil {
			worlds[p.Region] = append(worlds[p.Region], n)
		}
	}

	return worlds, nil
}

func (n *npc) inView(minX, minY, maxX, maxY float64) bool {
	if n.data.Hidden {
		return false
	}

	c := n.actor
	left, top := c.X-float64(c.ClassAnchorX), c.Y-float64(c.ClassAnchorY)

	return left <= maxX && top <= maxY && left+float64(c.CompMaxWidth) >= minX && top+float64(c.CompMaxHeight) >= minY
}

func (n *npc) setFrame() {
	c := n.actor

	ids := n.data.Idle
	if c.Moving && len(n.data.Walk) > 0 {
		ids = n.data.Walk
	}

	// The bank only stores half the compass, including both poles.
	d := min(n.facing, 16-n.facing)
	id := ids[(d*(len(ids)-1)+4)/8]
	s := n.sprites

	frame, ok := s.animations.Frame(id, c.AnimIdx)
	if !ok || frame.ImageBank != 1 || frame.ImageIndex < 0 {
		return
	}

	img, cached := s.images[frame.ImageIndex]
	if !cached {
		cell, err := s.bank.DecodeCell(int(frame.ImageIndex))
		if err != nil {
			log.Printf("NPC %q: image %d: %v", n.name, frame.ImageIndex, err)
		} else {
			img = ebitenImageFromObject(cell)
		}

		s.images[frame.ImageIndex] = img
	}

	if img == nil {
		return
	}

	// The two X offsets are the margins of the uncropped sprite.
	// Keep its centre above the feet even when the frame is asymmetric.
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	c.StandingSprite = img
	c.Mirrored = n.facing > 8

	c.ClassAnchorX = (w + int(frame.MirrorOffsetX) - int(frame.OffsetX)) / 2
	if c.Mirrored {
		c.ClassAnchorX = w - c.ClassAnchorX
	}

	c.ClassAnchorY = h - 3
	c.CompMaxWidth, c.CompMaxHeight = w, h
}

func (n *npc) face(x, y float64) {
	dx, dy := x-n.actor.X, y-n.actor.Y
	if dx != 0 || dy != 0 {
		if n.data.ID == 0 {
			n.actor.Face(dx, dy)
			return
		}

		n.facing = (int(math.Round(math.Atan2(-dx, -dy)*8/math.Pi)) + 16) % 16
	}
}

// Keep the interim 100 ms cadence until per-agent holds are known.
const npcAnimationTicksPerFrame = 4

func (g *Game) advanceNPCs() {
	if g.heroScript.scripted && g.cutaway != nil {
		g.stepNPC(&g.heroScript)
	}

	actors := g.npcs[g.region]
	for i := range actors {
		n := &actors[i]

		c := n.actor
		if c.Frozen {
			continue
		}

		moving := g.stepNPC(n)
		if c.Moving != moving {
			c.Moving = moving
			c.AnimIdx, c.AnimTick = 0, 0
		}

		c.AnimTick++
		if c.AnimTick == npcAnimationTicksPerFrame {
			c.AnimIdx++
			c.AnimTick = 0
		}

		n.setFrame()
	}
}
