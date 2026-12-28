// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"image"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

var bagArea = image.Rect(16, 55, 296, 255)

type itemDrag struct {
	class, index  int
	slot          string // empty for an inventory stack
	start, offset image.Point
	moving        bool
}

func (b *inventory) itemBox(index int) image.Rectangle {
	pt, ok := b.positions[b.visible[index].index]
	if !ok {
		cell := image.Pt(bagArea.Dx()/columns, bagArea.Dy()/(pageSize/columns))
		pt = bagArea.Min.Add(image.Pt(cell.X*(index%columns), cell.Y*(index%pageSize/columns))).Add(cell.Div(2))
	}

	return image.Rect(-24, -22, 24, 22).Add(pt)
}

// A pickup or handover can change which stacks share a page. Repack a
// conflicting page rather than leave one item hidden under another.
func (b *inventory) checkLayout() {
	for first := 0; first < len(b.visible); first += pageSize {
		page := b.visible[first:min(first+pageSize, len(b.visible))]
		for i := range page {
			box := b.itemBox(first + i)
			if !box.In(bagArea) || b.overlaps(first+i, box) {
				for _, stack := range page {
					delete(b.positions, stack.index)
				}

				break
			}
		}
	}
}

func (b *inventory) overlaps(index int, box image.Rectangle) bool {
	first := index / pageSize * pageSize
	for j := first; j < min(first+pageSize, len(b.visible)); j++ {
		if j != index && b.itemBox(j).Overlaps(box) {
			return true
		}
	}

	return false
}

func (b *inventory) pickItem(id plate, pt image.Point) *itemDrag {
	switch id {
	case gearPlate:
		for i, box := range wornBoxes {
			slot := equipSlots[i]
			if index, ok := b.worn[slot]; ok && pt.In(box) {
				return &itemDrag{class: b.items[index], index: index, slot: slot}
			}
		}
	case bagPlate:
		first := b.selected / pageSize * pageSize
		for i := first; i < min(first+pageSize, len(b.visible)); i++ {
			box := b.itemBox(i)
			if pt.In(box) {
				b.selected = i
				return &itemDrag{class: b.visible[i].class, index: b.visible[i].index, offset: box.Min.Add(box.Max).Div(2).Sub(pt)}
			}
		}
	}

	return nil
}

func (g *Game) updateItemDrag() {
	b := &g.bag

	d := b.drag
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) || inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight) || !ebiten.IsFocused() {
		b.drag = nil
		return
	}

	if delta := image.Pt(ebiten.CursorPosition()).Sub(d.start); delta.X*delta.X+delta.Y*delta.Y >= 16 {
		d.moving = true
	}

	if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		return
	}

	b.drag = nil

	if d.moving {
		id, pt := g.plateUnderCursor()
		g.dropItem(d, id, pt)
	} else if d.slot != "" {
		g.unequip(d.slot)
	} else {
		g.equipItem(d.index, true)
	}
}

func (g *Game) dropItem(d *itemDrag, id plate, pt image.Point) {
	b := &g.bag

	if id == gearPlate && d.slot == "" {
		for i, box := range wornBoxes {
			if pt.In(box) {
				g.equip(equipSlots[i], d.index)
				return
			}
		}
	}

	if id != bagPlate || !pt.In(bagArea) {
		return
	}

	if d.slot != "" && b.tab != g.itemTab(d.class) {
		g.showTab(g.itemTab(d.class))
	}

	index := slices.IndexFunc(b.visible, func(s itemStack) bool { return s.index == d.index })
	if d.slot == "" && index < 0 {
		return
	}

	center := pt.Add(d.offset)
	half := image.Pt(24, 22)
	center.X = max(bagArea.Min.X+half.X, min(center.X, bagArea.Max.X-half.X))

	center.Y = max(bagArea.Min.Y+half.Y, min(center.Y, bagArea.Max.Y-half.Y))
	box := image.Rectangle{Min: center.Sub(half), Max: center.Add(half)}

	first := b.selected / pageSize * pageSize
	for j := first; j < min(first+pageSize, len(b.visible)); j++ {
		if j != index && b.itemBox(j).Overlaps(box) {
			return
		}
	}

	if b.positions == nil {
		b.positions = make(map[int]image.Point)
	}

	b.positions[d.index] = center
	if d.slot != "" {
		g.unequip(d.slot)

		b.selected = max(0, slices.IndexFunc(b.visible, func(s itemStack) bool { return s.index == d.index }))
	}
}
