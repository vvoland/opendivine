// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"image"
	"slices"

	"grono.dev/opendivine/pkg/assets/objects"
)

type objectLabel struct {
	index, scale int
	box          image.Rectangle
	lines        []tipRow
}

// div.exe 0x4a523b checks direct movement, with an explicit exception for
// the Ancient Pyramid. A container being movable isn't enough.
func (g *Game) objectLabels() []objectLabel {
	if !g.showObjects || g.catalog == nil || g.bag.art == nil || g.cutaway != nil || g.talk.Active() || g.journal.open || g.bag.drag != nil {
		return nil
	}

	const ancientPyramid = 0x14af

	var labels []objectLabel

	scale := int(uiScale(g.winW, g.winH))
	shroud := g.visibleShroud()

	view := image.Rect(0, 0, g.winW, g.winH)
	for i := range g.insts {
		in := &g.insts[i]
		if in.hidden() || in.ObjID < 0 || in.ObjID >= len(g.catalog.Entries) {
			continue
		}

		cat := &g.catalog.Entries[in.ObjID]
		if !cat.HasSB(objects.SBDirectMove) && in.ObjID != ancientPyramid {
			continue
		}

		// 0x4a5291 checks visibility at the elevated anchor. Static objects
		// use the sprite origin for the box, animated items use the anchor.
		x, y := in.X, in.Y-in.Elev

		ax, ay := x+int(cat.AnchorX), y+int(cat.AnchorY)
		if in.AnimationIndex >= 0 {
			x, y = ax, ay
		}

		pos := image.Pt(int((float64(x)-g.camX)*g.zoom)+g.winW/2, int((float64(y)-g.camY)*g.zoom)+g.winH/2)
		if !pos.In(view) || shroud != nil && shroud.opaqueAt(float64(ax), float64(ay)) || g.roofAt(float64(ax), float64(ay)) {
			continue
		}

		lines := g.itemTip(in, g.condition(in), 1, false)
		if len(lines) == 0 {
			continue
		}

		box := image.Rectangle{Max: tipSize(lines, scale)}.Add(pos)
		labels = append(labels, objectLabel{index: i, scale: scale, box: box, lines: lines})
	}

	return labels
}

func (g *Game) labelAt(labels []objectLabel, x, y int) int {
	if !g.worldInputAt(x, y) {
		return -1
	}

	for _, label := range slices.Backward(labels) {
		if image.Pt(x, y).In(label.box) {
			return label.index
		}
	}

	return -1
}
