// SPDX-License-Identifier: GPL-3.0-only

// Package dialogue reads localized conversation text from dialogtxt.dat.
package dialogue

import (
	"encoding/binary"
	"errors"
	"fmt"
	"unicode/utf16"
)

// DecodeText returns the indexed UTF-16LE lines used by the dialogue nodes.
func DecodeText(data []byte) ([]string, error) {
	u32 := binary.LittleEndian.Uint32
	if len(data) < 12 || u32(data) != 1 || u32(data[4:]) != 1 {
		return nil, errors.New("dialogue: invalid text header")
	}

	n := int(u32(data[8:]))
	if n < 0 || n > (len(data)-12)/8 {
		return nil, errors.New("dialogue: truncated text index")
	}

	blob := data[12+8*n:]

	lines := make([]string, n)
	for i := range lines {
		entry := data[12+8*i:]

		off, size := int(u32(entry)), int(u32(entry[4:]))
		if off < 0 || size < 0 || size%2 != 0 || off > len(blob)-size {
			return nil, fmt.Errorf("dialogue: invalid text span at index %d", i)
		}

		units := make([]uint16, size/2)
		for j := range units {
			units[j] = binary.LittleEndian.Uint16(blob[off+2*j:]) - 1
		}

		lines[i] = string(utf16.Decode(units))
	}

	return lines, nil
}
