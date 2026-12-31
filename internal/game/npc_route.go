// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"image"
	"slices"
	"sort"

	"grono.dev/opendivine/internal/game/collision"
)

// Plan in walk cells, retaining the actor's subcell offset.
// Return world positions in reverse order so a completed leg can be popped.
func (g *Game) npcRoute(from, to image.Point) []image.Point {
	start := image.Pt(collision.CellUV(from.X, from.Y))

	goal := image.Pt(collision.CellUV(to.X, to.Y))
	if start == goal || g.walkGrid.BlockedUV(goal.X, goal.Y, collision.MoverMask) {
		return nil
	}

	path := g.directPath(start, goal)
	if path == nil {
		path = g.detour(start, goal)
	}

	for i, p := range path {
		d := p.Sub(start)
		path[i] = from.Add(image.Pt(d.X-d.Y, d.Y).Mul(cellPx / 2))
	}

	slices.Reverse(path)

	return path
}

// 0x5706d0 rasterizes from the low end of the major axis.
// Half-cell ties round down for negative slopes, even on the return trip.
func (g *Game) directPath(start, goal image.Point) []image.Point {
	d := goal.Sub(start)

	length := max(d.X, -d.X, d.Y, -d.Y)
	if length == 0 || approachDistance(d) >= 0x800 {
		return nil
	}

	round := length / 2
	if d.X*d.Y < 0 {
		round = (length - 1) / 2
	}

	line := make([]image.Point, length+1)
	for i := range line {
		p := start.Mul(length - i).Add(goal.Mul(i)).Add(image.Pt(round, round)).Div(length)
		if g.walkGrid.BlockedUV(p.X, p.Y, collision.MoverMask) {
			return nil
		}

		line[i] = p
	}

	// 0x56fd50 takes the longest single heading in the next three cells.
	// If it clips a corner, the whole line fails validation (0x56fe20).
	path := line[:0]
	for i := 0; i < length; {
		p := line[i]

		next, dir := i, -1
		for j := min(i+3, length); j > i; j-- {
			dir = legDirection(p, line[j])
			if dir >= 0 {
				next = j
				break
			}
		}

		if dir < 0 || !g.walkGrid.WalkableUV(p.X, p.Y, dir, collision.MoverMask) {
			return nil
		}

		path = append(path, line[next])
		i = next
	}

	return path
}

func legDirection(from, to image.Point) int {
	d := to.Sub(from)
	return slices.Index(collision.Dir16[:], collision.Step{Du: d.X, Dv: d.Y})
}

type pathNode struct {
	cell        image.Point
	parent      *pathNode
	cost, score int
	backward    bool
}

// 0x5709e0 alternates between two A* frontiers and stops on first contact.
// Neighbours with equal scores go before older entries (0x5717ee).
func (g *Game) detour(start, goal image.Point) []image.Point {
	// 0x61ddb8, indexed by the isometric direction, not world distance.
	stepCost := [...]int{14, 37, 22, 32, 10, 14, 10, 22, 14, 36, 22, 31, 10, 14, 10, 22}
	ends := [2]image.Point{start, goal}
	seen := make(map[image.Point]*pathNode)

	var open [2][]*pathNode

	for side, p := range ends {
		n := &pathNode{cell: p, backward: side == 1}
		seen[p] = n
		open[side] = append(open[side], n)
	}

	// Default pathfinding power (0x570c9b), one expansion per side per round.
	for round := 1; round < 0x800; round++ {
		for side := range open {
			q := open[side]
			if len(q) == 0 {
				return nil
			}

			n := q[0]
			q = q[1:]

			for dir, d := range collision.Dir16 {
				p := n.cell.Add(image.Pt(d.Du, d.Dv))
				if !g.walkGrid.WalkableUV(n.cell.X, n.cell.Y, dir, collision.MoverMask) {
					continue
				}
				// Climb and corner checks can differ in the travel direction.
				if n.backward && !g.walkGrid.WalkableUV(p.X, p.Y, (dir+8)%16, collision.MoverMask) {
					continue
				}

				prev := seen[p]
				if prev != nil && prev.backward != n.backward {
					return joinPath(n, prev)
				}

				cost := n.cost + stepCost[dir]
				if prev != nil {
					if cost >= prev.cost {
						continue
					}

					i := slices.Index(q, prev)
					if i < 0 {
						continue // already closed
					}

					q = slices.Delete(q, i, i+1)
				}

				score := cost + 10*approachDistance(p.Sub(ends[1-side]))
				next := &pathNode{cell: p, parent: n, backward: n.backward, cost: cost, score: score}
				seen[p] = next
				i := sort.Search(len(q), func(i int) bool { return q[i].score >= score })
				q = slices.Insert(q, i, next)
			}

			open[side] = q
		}
	}

	return nil
}

func joinPath(a, b *pathNode) []image.Point {
	if a.backward {
		a, b = b, a
	}

	var path []image.Point
	for ; a.parent != nil; a = a.parent {
		path = append(path, a.cell)
	}

	slices.Reverse(path)

	for ; b != nil; b = b.parent {
		path = append(path, b.cell)
	}

	return path
}
