// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"fmt"
	"image/color"
	"slices"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// Track removed placements separately from carried items. Handing an item
// over must not put it back in the world on the next region load.
type placement struct {
	region, ordinal int
}

type inventory struct {
	taken map[placement]bool
	items []int
	open  bool
}

func (g *Game) collect(in *objectInst) {
	if in.taken || in.Locked {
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
	g.syncCarried(in.ObjID)
}

func (g *Game) syncCarried(class int) {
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
	g.bag.items = slices.Delete(g.bag.items, i, i+1)
	g.syncCarried(class)
}

func (b *inventory) update() bool {
	if inpututil.IsKeyJustPressed(ebiten.KeyI) {
		b.open = !b.open
		return true
	}

	if b.open && inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		b.open = false
		return true
	}

	return b.open
}

func (g *Game) drawInventory(screen *ebiten.Image) {
	var text strings.Builder
	fmt.Fprintf(&text, "INVENTORY    /    Items: %d    /    I or Esc to close\n\n", len(g.bag.items))

	counts := make(map[string]int)

	var names []string

	for _, class := range g.bag.items {
		name := g.catalog.Entries[class].Name
		if counts[name] == 0 {
			names = append(names, name)
		}

		counts[name]++
	}

	for _, name := range names {
		fmt.Fprintf(&text, "%3d  %s\n", counts[name], name)
	}

	w, h := min(400, g.winW-16), 80+16*len(names)
	x, y := (g.winW-w)/2, (g.winH-h)/2
	vector.FillRect(screen, float32(x), float32(y), float32(w), float32(h), color.NRGBA{183, 142, 78, 255}, false)
	vector.FillRect(screen, float32(x+2), float32(y+2), float32(w-4), float32(h-4), color.NRGBA{13, 30, 30, 255}, false)
	ebitenutil.DebugPrintAt(screen, text.String(), x+16, y+16)
}
