// SPDX-License-Identifier: GPL-3.0-only

// Package gametext reads the localization tables in text.cmp.
package gametext

import (
	"encoding/binary"
	"fmt"
	"io"
)

// UI reads the interface group by string ID, not by record order.
// Only the primary text is displayed; consume the description to reach the next ID.
// Nonempty strings end in a NUL outside the byte count; empty ones omit it.
func UI(data []byte) (map[uint32]string, error) {
	return groupText(data, 10000)
}

func ObjectNames(data []byte) (map[uint32]string, error) {
	return groupText(data, 10)
}

func EquipmentNames(data []byte) (map[uint32]string, error) {
	return groupText(data, 14)
}

func groupText(data []byte, target uint32) (map[uint32]string, error) {
	if len(data) < 4 {
		return nil, io.ErrUnexpectedEOF
	}

	u32 := binary.LittleEndian.Uint32
	groups := u32(data)
	data = data[4:]
	labels := make(map[uint32]string)

	for range groups {
		if len(data) < 8 {
			return nil, io.ErrUnexpectedEOF
		}

		group, count := u32(data), u32(data[4:])

		data = data[8:]
		for range count {
			if len(data) < 4 {
				return nil, io.ErrUnexpectedEOF
			}

			id := u32(data)

			data = data[4:]
			for part := range 2 {
				if len(data) < 4 {
					return nil, io.ErrUnexpectedEOF
				}

				n := u32(data)
				data = data[4:]

				if n == 0 {
					continue
				}

				if uint64(n) >= uint64(len(data)) {
					return nil, io.ErrUnexpectedEOF
				}

				if data[n] != 0 {
					return nil, fmt.Errorf("unterminated text in group %d entry %d", group, id)
				}

				if group == target && part == 0 {
					labels[id] = string(data[:n])
				}

				data = data[n+1:]
			}
		}

		if group == target {
			return labels, nil
		}
	}

	return nil, fmt.Errorf("missing text group %d", target)
}
