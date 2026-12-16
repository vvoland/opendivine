// SPDX-License-Identifier: GPL-3.0-only

package objects

import "encoding/binary"

// LeverTrap returns a placed object's trap number from objects.x<n>.
// Match the placement too: not every world entry owns a live record.
func LeverTrap(heap []byte, handle uint32, x, y int, kind uint16) (uint32, bool) {
	const stride = 28
	if handle >= uint32(len(heap)/stride) {
		return 0, false
	}

	r := heap[handle*stride:]
	short := binary.LittleEndian.Uint16

	flags := binary.LittleEndian.Uint32(r)
	if flags&SLever == 0 || flags&SLocked != 0 || short(r[26:]) != kind || int(short(r[20:])) != x || int(short(r[22:])) != y {
		return 0, false
	}

	// Unlike the record header, packed values are MSB-first.
	// Skip the enabled fields before sb_lever (formats/osi-static.md).
	off := 4

	for bit, width := range [...]int{2, 1, 1, 2, 2, 2} {
		if flags&(1<<bit) != 0 {
			off += width
		}
	}

	return uint32(binary.BigEndian.Uint16(r[off:])), true
}
