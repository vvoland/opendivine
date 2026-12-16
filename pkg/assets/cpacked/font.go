// SPDX-License-Identifier: GPL-3.0-only

package cpacked

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
)

// Glyph is a positioned RGB565 sprite from an ML_FONT_01 font.
type Glyph struct {
	Cell          *Cell
	X, Y, Advance int
}

// DecodeFont reads the printable ASCII subset of a game bitmap font.
func DecodeFont(data []byte) ([128]Glyph, error) {
	var glyphs [128]Glyph

	const header = 22
	if len(data) < header+1024 || string(data[:11]) != "ML_FONT_01\x00" {
		return glyphs, errors.New("invalid bitmap font header")
	}

	word := binary.LittleEndian.Uint32
	for ch := 33; ch < 127; ch++ {
		// Offsets include the 256-word directory, but not the file header.
		p := int(word(data[header+4*ch:]))
		if p == 0 {
			continue
		}

		p += header
		if p < header+1024 || p > len(data)-26 {
			return glyphs, io.ErrUnexpectedEOF
		}

		rec := data[p:]
		if word(rec) != 0x98765432 || binary.LittleEndian.Uint16(rec[20:]) != uint16(ch) {
			return glyphs, fmt.Errorf("invalid record for %q", rune(ch))
		}

		// The 22-byte glyph header precedes a sprite whose size includes
		// the size word itself. Pass that word to the sprite decoder too.
		size := int(word(rec[22:]))
		if size < 12 || size > len(rec)-22 {
			return glyphs, io.ErrUnexpectedEOF
		}

		cell, err := decodeGlyph(rec[22 : 22+size])
		if err != nil {
			return glyphs, fmt.Errorf("glyph %q: %w", rune(ch), err)
		}

		glyphs[ch] = Glyph{Cell: cell, X: int(int32(word(rec[8:]))), Y: int(int32(word(rec[12:]))), Advance: int(word(rec[16:]))}
	}

	return glyphs, nil
}
