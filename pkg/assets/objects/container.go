// SPDX-License-Identifier: GPL-3.0-only

package objects

import "encoding/binary"

// Contents summarizes the inventory attached to one world placement.
type Contents struct {
	Count  int
	Weight uint64
	Locked bool
}

// Container follows the inventory handle into inv.i1 / inv.b1.
// An absent or invalid inventory is not evidence that the container is empty.
func (c *Catalog) Container(s State, index, slots []byte) *Contents {
	const indexSize, slotSize = 28, 40

	id, ok := s.word(1 << 30)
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

	result := Contents{Locked: s.Flags&SLocked != 0}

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

		result.Weight += uint64(c.Entries[kind].Weight) * uint64(u16(slot[16:])) * uint64(count)
		// Gold counts as one pile, not one item per coin (0x4af072).
		if kind == 773 {
			count = 1
		}

		result.Count += count
	}

	return &result
}
