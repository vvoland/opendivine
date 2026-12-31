// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"image"
	"log"
	"path/filepath"

	"github.com/hajimehoshi/ebiten/v2"
	"grono.dev/opendivine/pkg/assets/roofs"
)

type buildingRoof struct {
	roofs.Roof
	pixels  *image.NRGBA
	texture *ebiten.Image
	failed  bool
}

func (g *Game) loadRoofs() error {
	placements, err := roofs.Load(filepath.Join(g.gameDir, "static", "imagelists"), g.region)
	if err != nil {
		return err
	}

	g.rooms = make([]byte, worldCellsX*worldCellsY)

	g.roofs = make([]buildingRoof, len(placements))
	for i, r := range placements {
		g.roofs[i].Roof = r
	}

	return nil
}

func (g *Game) roofHidden(r *buildingRoof) bool {
	// The viewport follows the speaker rather than the hero during a cutaway.
	x, y := g.player.X, g.player.Y
	if g.cutaway != nil && g.cutaway.target != nil {
		actor := g.cutaway.target.actor
		x, y = actor.X, actor.Y
	}

	p := image.Pt(int(x), int(y))
	if p.X < 0 || p.Y < 0 || p.X >= worldXPx || p.Y >= worldYPx || !p.In(r.Bounds) {
		return false
	}

	const indoor = 0x04

	return g.rooms[p.Y/cellPx*worldCellsX+p.X/cellPx]&indoor != 0
}

func (r *buildingRoof) load() bool {
	if r.pixels == nil && !r.failed {
		pixels, err := r.Image()
		if err != nil {
			log.Printf("roof %v: %v", r.Bounds, err)
			r.failed = true

			return false
		}

		r.pixels = pixels
	}

	return r.pixels != nil
}

func (g *Game) roofAt(wx, wy float64) bool {
	p := image.Pt(int(wx), int(wy))

	for i := range g.roofs {
		r := &g.roofs[i]
		if !p.In(r.Bounds) || g.roofHidden(r) || !r.load() {
			continue
		}

		local := p.Sub(r.Bounds.Min)
		if r.pixels.NRGBAAt(local.X, local.Y).A != 0 {
			return true
		}
	}

	return false
}

func (g *Game) drawRoofs(screen *ebiten.Image, view image.Rectangle, worldToScreen func(float64, float64) (float64, float64)) {
	for i := range g.roofs {
		r := &g.roofs[i]
		if !r.Bounds.Overlaps(view) {
			r.pixels, r.texture = nil, nil
			continue
		}

		if g.roofHidden(r) || !r.load() {
			continue
		}

		if r.texture == nil {
			r.texture = ebiten.NewImageFromImage(r.pixels)
		}

		var op ebiten.DrawImageOptions
		op.GeoM.Scale(g.zoom, g.zoom)
		op.GeoM.Translate(worldToScreen(float64(r.Bounds.Min.X), float64(r.Bounds.Min.Y)))
		screen.DrawImage(r.texture, &op)
	}
}
