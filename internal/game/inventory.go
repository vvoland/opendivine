// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"image"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"grono.dev/opendivine/pkg/assets/nsound"
	"grono.dev/opendivine/pkg/assets/objects"
	"grono.dev/opendivine/pkg/assets/story"
)

// Track removed placements separately from carried items. Handing an item
// over must not put it back in the world on the next region load.
type placement struct {
	Region, Ordinal int
}

type inventory struct {
	taken      map[placement]bool
	items      []int
	gear       map[int]objects.Equipment
	rules      []objects.DurabilityRule
	conditions []itemCondition
	worn       map[string]int // slot -> index in items, not a second copy
	plates     []plate        // back to front
	container  *objectInst
	selected   int
	keyboard   bool
	drag       *itemDrag
	scrollDrag scrollDrag
	positions  map[int]image.Point // item index -> center on its inventory page
	stacks     []itemStack
	panel      *ebiten.Image
	art        *sheetArt
	tab        int
	visible    []itemStack
}

func (g *Game) collect(in *objectInst) {
	if in.taken || in.locked() {
		return
	}

	if g.bag.taken == nil {
		g.bag.taken = make(map[placement]bool)
	}

	g.bag.taken[placement{g.region, in.ordinal}] = true
	in.taken = true

	g.hasDest = false
	if in.ColliderIdx >= 0 {
		c := &g.colliders[in.ColliderIdx]
		g.walkGrid.Unstamp(c.cube)
		c.cube.Mask = 0
	}

	g.bag.items = append(g.bag.items, in.ObjID)
	if c := g.condition(in); c != nil {
		c.Carried = len(g.bag.items)
	}

	g.equipItem(len(g.bag.items)-1, false)
	g.syncCarried(in.ObjID)
	g.objectSound(in.ObjID, nsound.Move)
	// Osiris identifies the placement, not the inventory class. Refreshing
	// the bag or restoring a save must not fire the pickup again.
	if id, named := in.state.StoryID(); named && g.talk.entries != nil {
		e := g.talk.entries
		if object, ok := e.Lookup(story.SymbolObject, id); ok {
			e.emit("NpcGetsObject", e.actors["Hero"], object)
		}
	}
}

func (g *Game) syncCarried(class int) {
	g.refreshBag()

	if g.talk.Session == nil {
		return
	}

	for _, id := range g.talk.bindings.Carry[uint32(class)] {
		g.talk.SetEvent(id, g.carriedItem(id) >= 0)
	}
}

func (g *Game) carriedItem(event uint32) int {
	for i, class := range g.bag.items {
		if slices.Contains(g.talk.bindings.Carry[uint32(class)], event) {
			return i
		}
	}

	return -1
}

func (g *Game) bindInventory() {
	previous := g.talk.EventChanged
	g.talk.EventChanged = func(id uint32, value bool) {
		if previous != nil {
			previous(id, value)
		}

		if !value && g.talk.Active() && g.talk.speaker != "" && g.talk.bindings.TransferOnClear {
			g.handOver(id)
		}
	}
}

// Transfer one matching item to the speaker. Other variants still satisfy
// the group's possession condition.
func (g *Game) handOver(event uint32) {
	i := g.carriedItem(event)
	if i < 0 {
		return
	}

	class := g.bag.items[i]
	g.removeItem(i)
	g.refreshAppearance()
	g.syncCarried(class)
}

func (g *Game) removeItem(i int) {
	for slot, idx := range g.bag.worn {
		switch {
		case idx == i:
			delete(g.bag.worn, slot)
		case idx > i:
			g.bag.worn[slot]--
		}
	}

	g.bag.items = slices.Delete(g.bag.items, i, i+1)

	g.bag.conditions = slices.DeleteFunc(g.bag.conditions, func(c itemCondition) bool { return c.Carried == i+1 })
	for j := range g.bag.conditions {
		if g.bag.conditions[j].Carried > i+1 {
			g.bag.conditions[j].Carried--
		}
	}

	g.bag.drag = nil
	delete(g.bag.positions, i)

	for j := i + 1; j <= len(g.bag.items); j++ {
		if pt, ok := g.bag.positions[j]; ok {
			g.bag.positions[j-1] = pt
			delete(g.bag.positions, j)
		}
	}
}

type itemStack struct {
	class, count, index int
}

// Only classes with a packed quantity can share a bag cell.
func (b *inventory) groupItems(catalog *objects.Catalog) {
	b.stacks = b.stacks[:0]

	index := make(map[int]int)

	for idx, class := range b.items {
		if b.isWorn(idx) {
			continue
		}

		if catalog.Entries[class].HasS(objects.SQuantity) {
			if i, ok := index[class]; ok {
				b.stacks[i].count++
				continue
			}

			index[class] = len(b.stacks)
		}

		b.stacks = append(b.stacks, itemStack{class: class, index: idx, count: 1})
	}

	b.selected = max(0, min(b.selected, len(b.stacks)-1))
}
