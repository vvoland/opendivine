// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"image"
	"slices"
	"strconv"

	"grono.dev/opendivine/pkg/assets/nsound"
	"grono.dev/opendivine/pkg/assets/objects"
)

func (g *Game) openContainer(in *objectInst) {
	if g.bag.art == nil || in.contents == nil || in.locked() || g.bag.container == in {
		return
	}

	g.closeContainer()

	if in.state.Flags&objects.SBroken == 0 {
		g.objectSound(in.ObjID, nsound.Use)
	}

	in.state.Flags &^= objects.SClosed
	in.Open = true
	g.bag.container = in
	g.openOrClosePlate(containerPlate)
}

func (g *Game) closeContainer() {
	b := &g.bag
	if b.container == nil {
		return
	}

	if i := slices.Index(b.plates, containerPlate); i >= 0 {
		b.plates = slices.Delete(b.plates, i, i+1)
	}

	if b.container.state.Flags&objects.SBroken == 0 {
		g.objectSound(b.container.ObjID, nsound.Close)
		b.container.state.Flags |= objects.SClosed
		b.container.Open = false
	}

	b.container = nil
}

// inv.b1 stores the item's origin relative to the Object Inventory Items
// subwindow in inventpl.bmg, not its position on the player's bag grid.
func (g *Game) containerBox(item objects.ContainerItem) image.Rectangle {
	im := g.bagIcon(item.Kind)
	if im == nil {
		return image.Rectangle{}
	}

	// Inner item area starts at (2,2) inside the (12,15) subwindow.
	pt := item.Position.Add(image.Pt(14, 17))

	return im.Bounds().Add(pt)
}

func (g *Game) drawContainer(cursor image.Point) itemStack {
	g.sheetButton(209, image.Pt(297, 15), cursor, false)
	g.sheetButton(213, image.Pt(297, 189), cursor, false)
	blit(g.bag.panel, g.bag.art.images[291], 297, 42)

	var inspect itemStack

	for _, item := range g.bag.container.contents.Items {
		box := g.containerBox(item)
		if box.Empty() {
			continue
		}

		blit(g.bag.panel, g.bagIcon(item.Kind), box.Min.X, box.Min.Y)

		if item.Quantity > 1 {
			g.bag.art.small.left(g.bag.panel, box.Min.X, box.Min.Y, strconv.Itoa(item.Quantity))
		}

		if cursor.In(box) {
			inspect = itemStack{class: item.Kind, count: item.Quantity}
		}
	}

	return inspect
}

func (g *Game) takeFromContainer(cursor image.Point) {
	in := g.bag.container
	if in == nil || in.locked() || g.interactionDistance(in) > useReach {
		return
	}

	for _, item := range slices.Backward(in.contents.Items) {
		if !cursor.In(g.containerBox(item)) {
			continue
		}

		for range item.Quantity {
			g.bag.items = append(g.bag.items, item.Kind)
		}

		in.contents.Remove(item.Slot)
		g.recordObject(in)
		key := placement{g.region, in.ordinal}
		change := g.changedObjects[key]
		change.Looted = append(change.Looted, item.Slot)
		g.changedObjects[key] = change
		g.syncCarried(item.Kind)
		g.objectSound(item.Kind, nsound.Move)

		return
	}
}
