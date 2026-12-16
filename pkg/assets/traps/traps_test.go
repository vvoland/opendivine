// SPDX-License-Identifier: GPL-3.0-only

package traps

import (
	"encoding/binary"
	"testing"

	"gotest.tools/v3/assert"
)

func TestOnlyStandaloneTeleports(t *testing.T) {
	t.Parallel()

	// A later state must not be offered as a direct exit. The tail also
	// disables one otherwise valid exit after the effects have been read.
	data := []byte("TrapsV0.935 25-02-2002\x00")
	for _, v := range []uint32{
		3, 0, 0, 0, 1, 0,
		0, 0, 2, 2, 1, 0, 0, 0, 0,
		0, 0, 0, 28, 0, 0, 0,
		2, 1, 2, 24, 0, 10,
		0, 0, 1, 1, 1, 1, 0, 0, 0,
		2, 0, 2, 24, 0, 11,
		0, 0, 1, 1, 1, 2, 0, 0, 0,
		2, 0, 2, 24, 0, 12,
		0, 1,
	} {
		data = binary.LittleEndian.AppendUint32(data, v)
	}

	targets, err := Teleports(data)
	assert.NilError(t, err)
	assert.DeepEqual(t, targets, map[uint32]uint32{2: 12})

	_, err = Teleports(data[:len(data)-1])
	assert.Assert(t, err != nil)
}
