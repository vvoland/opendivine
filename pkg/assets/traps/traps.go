// SPDX-License-Identifier: GPL-3.0-only

// Package traps reads the trap effects restored from startup data.000.
package traps

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
)

// Teleports maps trap indices to global/location.001 indices.
// Only unconditional single-state teleports can be used without running
// the trap state machine (re_docs/formats/savegame.md, TrapsV0.935).
func Teleports(data []byte) (map[uint32]uint32, error) {
	const marker = "TrapsV0.935 25-02-2002\x00"

	_, b, ok := bytes.Cut(data, []byte(marker))
	if !ok {
		return nil, errors.New("traps: missing TrapsV0.935 block")
	}

	if len(b) < 24 {
		return nil, io.ErrUnexpectedEOF
	}

	word := binary.LittleEndian.Uint32
	count, flagged := word(b), word(b[16:])
	b = b[24:]
	targets := make(map[uint32]uint32)
	sizes := [...]int{28, 24, 24, 24, 28, 28}

	for id := range count {
		if len(b) < 36 {
			return nil, io.ErrUnexpectedEOF
		}

		states, effects := word(b[8:]), word(b[12:])
		simple := word(b) == 0 && states == 1 && effects == 1
		b = b[36:]

		for range effects {
			if len(b) < 4 {
				return nil, io.ErrUnexpectedEOF
			}

			kind := word(b)
			if kind >= uint32(len(sizes)) {
				return nil, fmt.Errorf("trap %d: unknown effect %d", id, kind)
			}

			if len(b) < sizes[kind] {
				return nil, io.ErrUnexpectedEOF
			}

			// Type 2 is CTrapTeleportState. The serialized target follows
			// the state, type, size and parameter, not the live vtable.
			if simple && kind == 2 && word(b[16:]) == 0 {
				targets[id] = word(b[20:])
			}

			b = b[sizes[kind]:]
		}
	}

	// The loader also applies flag 4 to traps listed in the tail.
	for range flagged {
		if len(b) < 8 {
			return nil, io.ErrUnexpectedEOF
		}

		delete(targets, word(b[4:]))
		b = b[8:]
	}

	return targets, nil
}
