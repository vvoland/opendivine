// SPDX-License-Identifier: GPL-3.0-only

package objects

import (
	"encoding/binary"
	"testing"

	"gotest.tools/v3/assert"
)

func TestLeverTrapMatchesUnlockedPlacement(t *testing.T) {
	t.Parallel()

	heap := make([]byte, 2*28)
	r := heap[28:]
	// Two packed fields (2 bytes and 1 byte) precede the trap number.
	const flags = SLever | 3
	binary.LittleEndian.PutUint32(r, flags)
	r[7], r[8] = 1, 2
	r[20], r[22], r[26] = 10, 20, 30

	trap, ok := LeverTrap(heap, 1, 10, 20, 30)
	assert.Assert(t, ok)
	assert.Equal(t, trap, uint32(258))

	_, ok = LeverTrap(heap, 1, 11, 20, 30)
	assert.Assert(t, !ok)
	_, ok = LeverTrap(heap, 1, 10, 20, 31)
	assert.Assert(t, !ok)
	_, ok = LeverTrap(heap[:len(heap)-1], 1, 10, 20, 30)
	assert.Assert(t, !ok)

	binary.LittleEndian.PutUint32(r, flags|SLocked)

	_, ok = LeverTrap(heap, 1, 10, 20, 30)
	assert.Assert(t, !ok)
}
