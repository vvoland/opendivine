// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"image"

	"grono.dev/opendivine/pkg/assets/region"
)

const (
	dungeonMaskFirstRow = 256
	surfaceMaskFirstRow = 512
	surfaceMaskEndRow   = 640
	surfaceBoundaryY    = surfaceMaskFirstRow * cellPx
)

// Only the surface mask and restoration include the rightmost corner column.
var (
	dungeonMaskBounds = image.Rect(0, dungeonMaskFirstRow, worldCellsX, worldCellsY)
	surfaceMaskBounds = image.Rect(0, surfaceMaskFirstRow, shroudWidth, surfaceMaskEndRow)
	restoreBounds     = image.Rect(0, dungeonMaskFirstRow, shroudWidth, worldCellsY)
)

type shroudMode uint8

const (
	shroudUnrestricted shroudMode = iota
	shroudSurface
	shroudDungeon
)

type shroudRegion struct {
	mode    shroudMode
	outline *region.Record
}

func (r shroudRegion) bounds() image.Rectangle {
	switch r.mode {
	case shroudSurface:
		return surfaceMaskBounds
	case shroudDungeon:
		return dungeonMaskBounds
	default:
		return image.Rectangle{}
	}
}

func (g *Game) shroudRegion() shroudRegion {
	if p := g.shroudPolygon(); p != nil {
		return shroudRegion{mode: shroudDungeon, outline: p}
	}

	if g.player.Y < surfaceBoundaryY {
		return shroudRegion{mode: shroudSurface}
	}

	return shroudRegion{mode: shroudUnrestricted}
}

// The dungeon table selects the index; the shroud table supplies the more
// detailed outline at that index. The two shapes need not contain the same points.
func (g *Game) shroudPolygon() *region.Record {
	dungeons, outlines := g.namedRegions[dungeonRegionTable], g.namedRegions[shroudRegionTable]
	if dungeons == nil || dungeons.Tag != region.SubTagDungeon {
		return nil
	}

	for i := range dungeons.Records {
		d := &dungeons.Records[i]
		if d.WorldID != uint32(g.region) || d.Var2 != 0 || !d.Contains(g.player.X, g.player.Y) {
			continue
		}

		if outlines != nil && outlines.Tag == region.SubTagShroud && i < len(outlines.Records) {
			p := &outlines.Records[i]
			if p.WorldID == d.WorldID && len(p.Vertices) >= 3 {
				return p
			}
		}

		return d
	}

	return nil
}

func (s *shroud) restore(area image.Rectangle) {
	for y := area.Min.Y; y < area.Max.Y; y++ {
		for x := area.Min.X; x < area.Max.X; x++ {
			i := y*shroudWidth + x
			s.levels[i] = s.levels[i].restore()
		}
	}
}

func (s *shroud) setRegion(next shroudRegion) {
	if s.region == next {
		return
	}

	previous := s.region.bounds()
	s.restore(previous)
	s.region = next
	s.dirty = s.dirty.Union(previous).Union(next.bounds())

	switch next.mode {
	case shroudSurface:
		s.maskSurface()
	case shroudDungeon:
		s.maskDungeon(next.outline)
	}
}

func (s *shroud) maskSurface() {
	for i := surfaceMaskBounds.Min.Y * shroudWidth; i < surfaceMaskBounds.Max.Y*shroudWidth; i++ {
		s.levels[i] = s.levels[i].hide()
	}
}

func (s *shroud) maskDungeon(p *region.Record) {
	var bounds image.Rectangle

	for _, v := range p.Vertices {
		x, y := int(v.X/cellPx), int(v.Y/cellPx)
		bounds = bounds.Union(image.Rect(x, y, x+1, y+1))
	}

	area := dungeonMaskBounds
	for y := area.Min.Y; y < area.Max.Y; y++ {
		for x := area.Min.X; x < area.Max.X; x++ {
			i := y*shroudWidth + x
			if image.Pt(x, y).In(bounds) && p.Contains(float64(x*cellPx), float64(y*cellPx)) {
				s.levels[i] = s.levels[i].allowReveal()
			} else {
				s.levels[i] = s.levels[i].hide()
			}
		}
	}
}
