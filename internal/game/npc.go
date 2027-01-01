// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"fmt"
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
	"grono.dev/opendivine/pkg/assets/assetid"
	"grono.dev/opendivine/pkg/assets/cpacked"
)

type npc struct {
	name         string
	actor        *character.Character
	data         *agentclass.NPC
	sprites      *npcSprites
	facing       int // 0..15, north through west, south and east
	action       int
	loopAction   bool
	wait         int
	walk         *mover.Mover
	approach     *npcApproach
	attackTarget *int // placement ID; zero is the hero
	storyFrame   string
	route        []image.Point
	scripted     bool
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

	index, err := os.ReadFile(filepath.Join(base, fmt.Sprintf("apackedi.%d", assetid.NPCAnimations)))
	if err != nil {
		return nil, err
	}

	frames, err := os.ReadFile(filepath.Join(base, fmt.Sprintf("apackedb.%d", assetid.NPCAnimations)))
	if err != nil {
		return nil, err
	}

	animations, err := apacked.Decode(index, frames)
	if err != nil {
		return nil, err
	}

	bank, err := openImagelist(dir, assetid.NPCs)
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

func (n *npc) animationID() int {
	ids := n.data.Actions[n.action]
	// The bank only stores half the compass, including both poles.
	d := min(n.facing, 16-n.facing)

	return ids[(d*(len(ids)-1)+4)/8]
}

func (n *npc) setFrame() {
	c := n.actor
	id := n.animationID()
	s := n.sprites

	if id < 0 || id >= len(s.animations.Records) {
		return
	}

	frames := int(s.animations.Records[id].FrameCount)
	if n.action != 0 && !n.loopAction && c.AnimIdx >= frames {
		n.setAction(0, false)
		n.setFrame()

		return
	}

	frame, ok := s.animations.Frame(id, c.PlaybackFrame(frames, n.data.Playback[n.action]))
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

	// Anchor the uncropped canvas, not the last opaque row. The foot
	// line is half a walk cell from its bottom (inclusive).
	c.ClassAnchorY = h + int(frame.MirrorOffsetY) - (cellPx/4 - 1)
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

func (g *Game) advanceNPCs() {
	if g.heroScript.scripted && g.cutaway != nil {
		n := &g.heroScript
		x, y := g.player.X, g.player.Y

		moving := g.stepNPC(n)
		if moving || x != g.player.X || y != g.player.Y {
			// The script owns a separate mover. Resume player control at
			// the new feet position rather than at the start of the scene.
			g.mover = mover.New(g.walkGrid, playerMask, g.player.X, g.player.Y, heroWalkSpeed)
			n.action = 0
		}

		if n.action != 0 {
			if g.player.ScriptAction(n.action) && !n.loopAction {
				n.action = 0
			}
		} else {
			g.player.Step(g.player.X-x, g.player.Y-y, n.data.Running)
		}
	}

	actors := g.npcs[g.region]
	for i := range actors {
		n := &actors[i]

		c := n.actor
		if c.Frozen {
			continue
		}

		// A new action selected this tick must show its first frame.
		c.AdvancePlayback(n.data.Playback[n.action], len(n.data.Actions[n.action]))

		moving := g.stepNPC(n)
		if c.Moving != moving {
			c.Moving = moving

			n.setAction(0, false)
		}

		if moving {
			slot := 1
			if n.data.Running && len(n.data.Actions[12]) != 0 {
				slot = 12
			}

			if slot != n.action {
				n.setAction(slot, true)
			}
		}

		n.setFrame()
	}
}

func (n *npc) setAction(slot int, loop bool) {
	if slot >= len(n.data.Actions) || n.data.ID != 0 && len(n.data.Actions[slot]) == 0 {
		return
	}

	n.action, n.loopAction = slot, loop
	n.actor.AnimIdx, n.actor.AnimTick = 0, 0
}
