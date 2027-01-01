// SPDX-License-Identifier: GPL-3.0-only

package objects

import "encoding/binary"

// Placement reads the live state in objects.x<n>.
// Match the placement too: not every world entry owns a live record.
func Placement(heap []byte, handle uint32, x, y int, kind uint16) (State, bool) {
	const stride = 28
	if handle >= uint32(len(heap)/stride) {
		return State{}, false
	}

	r := heap[handle*stride:]
	short := binary.LittleEndian.Uint16

	if short(r[26:]) != kind || int(short(r[20:])) != x || int(short(r[22:])) != y {
		return State{}, false
	}

	return State{Flags: binary.LittleEndian.Uint32(r), values: r[4:20]}, true
}

type State struct {
	Flags  uint32
	values []byte
}

// StoryID resolves the sb_osiris property of a named placement.
func (s State) StoryID() (uint32, bool) {
	id, ok := s.word(SOsiris)
	return uint32(id), ok
}

// Unlike the header, packed values are MSB-first (div.exe 0x5918b0).
func (s State) word(flag uint32) (int, bool) {
	widths := [...]int{2, 1, 1, 2, 2, 2, 2, 0, 2, 0, 2, 1, 2, 0, 0, 0, 2, 1, 0, 2, 2, 0, 0, 2, 0, 0, 2, 2, 0, 0, 2, 2}
	off := 0

	for bit, width := range widths {
		mask := uint32(1) << bit
		if s.Flags&mask == 0 {
			continue
		}

		if mask == flag {
			if width != 2 || off+2 > len(s.values) {
				break
			}

			return int(binary.BigEndian.Uint16(s.values[off:])), true
		}

		off += width
	}

	return 0, false
}

// Trap identifies the destination even when a script must first unlock it.
func (s State) Trap() (uint32, bool) {
	trap, ok := s.word(SLever)
	return uint32(trap), ok
}

func LeverTrap(heap []byte, handle uint32, x, y int, kind uint16) (uint32, bool) {
	s, _ := Placement(heap, handle, x, y, kind)
	trap, ok := s.Trap()

	return trap, ok && s.Flags&SLocked == 0
}
