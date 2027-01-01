// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"image"
	"image/color"
	"math"
	"math/rand/v2"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
)

type storyEffects struct {
	Quake          int
	Heights        map[uint32]*objectHeight `json:",omitempty"`
	Bolts          []storyBolt              `json:",omitempty"`
	shakeX, shakeY float64
}

type storyBolt struct {
	From, To uint32 // storyIndex, not the current catalogue class
	Age      int
}

type objectHeight struct {
	Current, Target, Speed, Acceleration int
}

func (g *Game) changeHeight(in *objectInst, target, acceleration int) {
	if g.effects.Heights == nil {
		g.effects.Heights = make(map[uint32]*objectHeight)
	}

	g.effects.Heights[in.storyIndex] = &objectHeight{Current: in.Elev, Target: target, Acceleration: acceleration}
}

func (g *Game) stepStoryEffects() {
	fx := &g.effects
	if fx.Quake > 0 {
		fx.shakeX = float64(rand.IntN(2) * fx.Quake)
		fx.shakeY = float64(rand.IntN(2) * fx.Quake)
	}

	for index, h := range fx.Heights {
		in := g.storyObjects[index]
		if in == nil || h == nil || h.Current == h.Target {
			continue
		}

		// ChangeHeight(..., 512, 1) lifts the base by 1, 3, 6, 10, ...
		// pixels in successive poses in the original game.
		h.Speed += h.Acceleration
		if h.Current < h.Target {
			h.Current = min(h.Current+h.Speed, h.Target)
		} else {
			h.Current = max(h.Current-h.Speed, h.Target)
		}

		in.Elev = h.Current
	}

	for i := range fx.Bolts {
		fx.Bolts[i].Age++
	}

	fx.Bolts = slices.DeleteFunc(fx.Bolts, func(b storyBolt) bool { return b.Age >= 18 })
}

// The original arcs light up after six lift steps and track the moving base.
// Approximate the blue halo with overlapping additive spots along a jagged path.
func (g *Game) drawLightning(screen *ebiten.Image, project func(float64, float64) (float64, float64)) {
	for _, b := range g.effects.Bolts {
		from, to := g.storyObjects[b.From], g.storyObjects[b.To]
		if b.Age < 6 || from == nil || to == nil || from.hidden() || to.hidden() {
			continue
		}

		if g.boltGlow == nil {
			g.boltGlow = lightningGlow()
		}

		base := func(in *objectInst) (float64, float64) {
			cat := &g.catalog.Entries[in.ObjID]
			return float64(in.X + int(cat.AnchorX)), float64(in.Y + int(cat.AnchorY) - in.Elev)
		}
		x0, y0 := base(from)
		x1, y1 := base(to)
		// Keep the main bends stable between flashes, varying only the fine sparks.
		rng := rand.New(rand.NewPCG(uint64(b.From), uint64(b.To)))
		sparks := rand.New(rand.NewPCG(uint64(b.From), uint64(b.Age)))
		x, y := x0, y0

		n := max(1, int(math.Hypot(x1-x0, y1-y0)/48))
		for i := 1; i <= n; i++ {
			t := float64(i) / float64(n)

			nx, ny := x0+t*(x1-x0), y0+t*(y1-y0)
			if i < n {
				nx += rng.Float64()*56 - 28
				ny += rng.Float64()*56 - 28
			}

			steps := max(1, int(math.Hypot(nx-x, ny-y)))
			for j := range steps {
				f := float64(j) / float64(steps)
				sx, sy := project(x+f*(nx-x)+sparks.Float64()*4-2, y+f*(ny-y)+sparks.Float64()*4-2)
				op := &ebiten.DrawImageOptions{Blend: ebiten.BlendLighter}
				op.GeoM.Translate(-16, -16)
				op.GeoM.Scale(g.zoom, g.zoom)
				op.GeoM.Translate(sx, sy)
				screen.DrawImage(g.boltGlow, op)
			}

			x, y = nx, ny
		}
	}
}

func lightningGlow() *ebiten.Image {
	img := image.NewRGBA(image.Rect(0, 0, 32, 32))

	for y := range 32 {
		for x := range 32 {
			r := math.Hypot(float64(x-16), float64(y-16))
			core, halo := max(0, 1-r/3), max(0, 1-r/16)
			img.SetRGBA(x, y, color.RGBA{uint8(6*core + 2*halo), uint8(25*core + 5*halo), uint8(65*core + 11*halo), 255})
		}
	}

	return ebiten.NewImageFromImage(img)
}
