// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2"

	"grono.dev/opendivine/pkg/assets/apacked"
	"grono.dev/opendivine/pkg/assets/assetid"
	"grono.dev/opendivine/pkg/assets/objects"
)

func (g *Game) objectFrameCount(in *objectInst) int {
	i := int(in.AnimationIndex)
	if i < 0 || g.objectAnimations == nil || i >= len(g.objectAnimations.Records) {
		return 0
	}

	return int(g.objectAnimations.Records[i].FrameCount)
}

// div.exe 0x586150 places objects at rest on load. During play 0x582e7d
// approaches the same pose one frame per tick. Untargeted sequences loop.
func (in *objectInst) animationTarget(last int, sb uint32) (int, bool) {
	flags := in.state.Flags
	switch {
	case flags&objects.SBroken != 0:
		return last, true
	case flags&(objects.SDoor|objects.SChest) != 0:
		if flags&objects.SClosed != 0 {
			return 0, true
		}

		return last, true
	case flags&objects.SLever != 0:
		// Only the linked trap changes this pose (0x582ec4).
		return in.AnimationFrame, true
	default:
		return last, sb&objects.SBDontLoopAnimation != 0
	}
}

func (g *Game) advanceObjectAnimations() {
	if g.objectAnimations == nil {
		return
	}

	for i := range g.insts {
		in := &g.insts[i]

		count := g.objectFrameCount(in)
		if count < 2 {
			continue
		}

		sb := g.catalog.Entries[in.ObjID].SBFlags
		// Twinkles wait on the first frame for a 4% roll (0x582e2e).
		if in.AnimationFrame == 0 && sb&objects.SBTwinkle != 0 && rand.IntN(100) >= 4 {
			continue
		}

		target, fixed := in.animationTarget(count-1, sb)
		switch {
		case !fixed:
			in.AnimationFrame = (in.AnimationFrame + 1) % count
		case in.AnimationFrame < target:
			in.AnimationFrame++
		case in.AnimationFrame > target:
			in.AnimationFrame--
		}
	}
}

func (g *Game) objectAnimationFrame(in *objectInst) (apacked.Frame, bool) {
	f, ok := g.objectAnimations.Frame(int(in.AnimationIndex), in.AnimationFrame)
	return f, ok && f.ImageBank == assetid.Objects && f.ImageIndex >= 0
}

// objectImage returns the image and authored draw offsets for an object. An
// invalid or unavailable animation falls back to the object's static sprite.
func (g *Game) objectImage(in objectInst) (*ebiten.Image, int, int) {
	if frame, ok := g.objectAnimationFrame(&in); ok {
		if spr := g.objectSprite(int(frame.ImageIndex)); spr != nil {
			return spr.img, int(frame.OffsetX), int(frame.OffsetY)
		}
	}

	if spr := g.objectSprite(in.ObjID); spr != nil {
		return spr.img, 0, 0
	}

	return nil, 0, 0
}
