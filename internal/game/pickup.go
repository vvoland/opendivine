// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"image"

	"grono.dev/opendivine/internal/game/collision"
)

type useRoute struct {
	strike bool
	target *objectInst
	steps  []image.Point // world positions, last step first
}

// Wide debris can cover a cell that was walkable before the strike.
func (g *Game) strikeBlocked(in *objectInst, x, y int) bool {
	if !g.canStrike(in) || in.ColliderIdx < 0 {
		return false
	}

	next, ok := g.catalog.BreakTarget(in.ObjID)
	if !ok || g.collide0 == nil || next >= len(g.collide0.Records) {
		return true
	}

	debris := *in
	g.replaceKind(&debris, next, g.catalog.Entries[next].BreakAnimationIndex == 0)
	cube := g.objectCube(&debris, objectMask(&g.catalog.Entries[next], &debris))

	return cube.Mask&playerMask != 0 && cube.ContainsCell(x, y)
}

// Search for a walkable position that satisfies the actual reach check.
func (g *Game) routeToObject(in *objectInst) bool {
	const step = cellPx / 2 // walk grid, not the full map tile

	start := image.Pt(int(g.player.X), int(g.player.Y))

	steps, ok := g.walkRoute(start, playerMask, func(p image.Point) bool {
		// Leave a cell of slack for the mover's discrete final leg.
		return g.interactionDistanceAt(in, float64(p.X), float64(p.Y)) <= useReach-step && !g.strikeBlocked(in, p.X, p.Y)
	})
	if !ok {
		return false
	}

	goal := start
	if len(steps) > 0 {
		goal = steps[0]
	}

	g.mover.Update(0, 0, false)
	g.useRoute = &useRoute{target: in, strike: g.canStrike(in), steps: steps}
	g.destX, g.destY, g.hasDest = float64(goal.X), float64(goal.Y), true

	return true
}

func (g *Game) walkRoute(start image.Point, mask uint16, reached func(image.Point) bool) ([]image.Point, bool) {
	const step = cellPx / 2

	queue := []image.Point{start}
	parent := map[image.Point]image.Point{start: start}
	// Bound work for clicks on inaccessible objects.
	for head := 0; head < len(queue) && head < 4096; head++ {
		p := queue[head]
		if reached(p) {
			var steps []image.Point
			for q := p; q != start; q = parent[q] {
				steps = append(steps, q)
			}

			return steps, true
		}

		u, v := collision.CellUV(p.X, p.Y)
		for dir, d := range collision.Dir16 {
			next := p.Add(image.Pt(step*(d.Du-d.Dv), step*d.Dv))
			if _, seen := parent[next]; seen || !g.walkGrid.WalkableUV(u, v, dir, mask) {
				continue
			}

			parent[next] = p
			queue = append(queue, next)
		}
	}

	return nil, false
}

func (g *Game) approachObject() (float64, float64) {
	r := g.useRoute
	if len(r.steps) == 0 {
		g.useRoute = nil
		if g.interactionDistance(r.target) <= useReach {
			g.interact(r.target, r.strike)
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
