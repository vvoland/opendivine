// SPDX-License-Identifier: GPL-3.0-only

package story

import (
	"bytes"
	"encoding/binary"
	"testing"

	"gotest.tools/v3/assert"
)

func TestDecodeFactsAndGoals(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	buf.Write(storyTablesFixture())

	words := func(values ...uint32) {
		assert.NilError(t, binary.Write(&buf, binary.LittleEndian, values))
	}

	words(0, 0) // No nodes or adaptors.
	words(1, 1) // One database, ID 1.
	buf.WriteByte(1)
	words(1, 1) // Integer column, one row.

	arity := buf.Len()
	buf.Write([]byte{1, '0'})
	words(1, 42)

	words(1, 1) // One goal, ID 1.
	writeStoryString(&buf, "First")
	buf.WriteByte(0)
	words(0, 0) // No parents or children.
	buf.WriteByte(0)
	words(0, 1) // Empty init, one exit action.
	writeStoryString(&buf, "Finish")
	buf.Write([]byte{0, 0})
	words(0, 0) // No goal reference or global actions.

	fixture := buf.Bytes()
	s, err := Decode(bytes.NewReader(fixture))
	assert.NilError(t, err)
	assert.Equal(t, s.Databases[0].Rows[0][0].Bits, uint32(42))
	assert.Equal(t, s.Goals[0].Exit[0].Name, "Finish")
	assert.Equal(t, s.BytesRead, int64(len(fixture)))

	fixture[arity] = 2
	_, err = Decode(bytes.NewReader(fixture))
	assert.ErrorContains(t, err, "got 2 columns, want 1")
}
