// SPDX-License-Identifier: GPL-3.0-only

package objects

import (
	"encoding/binary"
	"image"
	"slices"

	"grono.dev/opendivine/pkg/assets/assetid"
)

// Contents summarizes the inventory attached to one world placement.
type Contents struct {
	Count  int
	Weight uint64
	Items  []ContainerItem
}

type ContainerItem struct {
	Slot, Kind, Quantity int
	Position             image.Point
	weight               uint64
	count                int
}

// Remove addresses the original slot, even after earlier items were taken.
func (c *Contents) Remove(slot int) {
	for i, item := range c.Items {
		if item.Slot == slot {
			c.Count -= item.count
			c.Weight -= item.weight
			c.Items = slices.Delete(c.Items, i, i+1)

			return
		}
	}
}

// Container follows the inventory handle into inv.i1 / inv.b1.
// An absent or invalid inventory is not evidence that the container is empty.
func (c *Catalog) Container(s State, index, slots []byte) *Contents {
	const indexSize, slotSize = 28, 40

	id, ok := s.word(SInventory)
	if !ok || id >= len(index)/indexSize {
		return nil
	}

	u32 := binary.LittleEndian.Uint32
	u16 := binary.LittleEndian.Uint16
	r := index[id*indexSize:]

	off, n := uint64(u32(r)), uint64(u32(r[4:]))
	if off+n*slotSize > uint64(len(slots)) {
		return nil
	}

	var result Contents

	for i := range n {
		slot := slots[off+i*slotSize:]

		kind := u32(slot[8:])
		if uint64(kind) >= uint64(len(c.Entries)) {
			return nil
		}

		stack := State{Flags: u32(slot[20:]), values: slot[24:40]}

		count := 1
		if stack.Flags&SQuantity != 0 {
			count, ok = stack.word(SQuantity)
			if !ok {
				return nil
			}
		}

		item := ContainerItem{Slot: int(i), Kind: int(kind), Quantity: count,
			Position: image.Pt(int(int32(u32(slot))), int(int32(u32(slot[4:])))),
			weight:   uint64(c.Entries[kind].Weight) * uint64(u16(slot[16:])) * uint64(count),
		}
		// Gold counts as one pile, not one item per coin (0x4af072).
		if kind == assetid.Gold {
			count = 1
		}

		item.count = count
		result.Items = append(result.Items, item)
		result.Weight += item.weight
		result.Count += count
	}

	return &result
}
