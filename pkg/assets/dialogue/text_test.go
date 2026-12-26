// SPDX-License-Identifier: GPL-3.0-only

package dialogue

import (
	"testing"

	"gotest.tools/v3/assert"
)

func TestDecodeText(t *testing.T) {
	t.Parallel()

	// Offsets are relative to the blob, not to the start of the file.
	data := []byte{
		1, 0, 0, 0, 1, 0, 0, 0, 2, 0, 0, 0,
		2, 0, 0, 0, 2, 0, 0, 0,
		0, 0, 0, 0, 2, 0, 0, 0,
		'B', 0, 0xe9, 0,
	}
	lines, err := DecodeText(data)
	assert.NilError(t, err)
	assert.DeepEqual(t, lines, []string{"è", "A"})

	for end := range data {
		_, err := DecodeText(data[:end])
		assert.Assert(t, err != nil)
	}
}
