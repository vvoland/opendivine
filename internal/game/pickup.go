// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"image"

	"grono.dev/opendivine/internal/game/collision"
)

type pickupRoute struct {
	item  *objectInst
	steps []image.Point // world positions, last step first
}

// Search for a walkable position that satisfies the actual pickup check.
func (g *Game) routeToPickup(in *objectInst) bool {
	const step = cellPx / 2 // walk grid, not the full map tile

	start := image.Pt(int(g.player.X), int(g.player.Y))
	queue := []image.Point{start}
	parent := map[image.Point]image.Point{start: start}
	// Bound work for clicks on inaccessible objects.
	for head := 0; head < len(queue) && head < 4096; head++ {
		p := queue[head]
		// Leave a cell of slack for the mover's discrete final leg.
		if g.interactionDistanceAt(in, float64(p.X), float64(p.Y)) <= useReach-step {
			r := &pickupRoute{item: in}
			for q := p; q != start; q = parent[q] {
				r.steps = append(r.steps, q)
			}

			g.mover.Update(0, 0, false)
			g.pickupRoute = r
			g.destX, g.destY, g.hasDest = float64(p.X), float64(p.Y), true

			return true
		}

		u, v := collision.CellUV(p.X, p.Y)
		for dir, d := range collision.Dir16 {
			next := p.Add(image.Pt(step*(d.Du-d.Dv), step*d.Dv))
			if _, seen := parent[next]; seen || !g.walkGrid.WalkableUV(u, v, dir, playerMask) {
				continue
			}

			parent[next] = p
			queue = append(queue, next)
		}
	}

	return false
}

func (g *Game) approachPickup() (float64, float64) {
	r := g.pickupRoute
	if len(r.steps) == 0 {
		g.pickupRoute = nil
		if g.interactionDistance(r.item) <= useReach {
			g.collect(r.item)
		}

		return 0, 0
	}

	i := len(r.steps) - 1
	p := r.steps[i]

	dx, dy := g.mover.Walk(float64(p.X), float64(p.Y))
	if !g.mover.Moving() {
		r.steps = r.steps[:i]
	}

	return dx, dy
}
