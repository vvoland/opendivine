// SPDX-License-Identifier: GPL-3.0-only

package agentclass

import (
	"bytes"
	"encoding/binary"
	"testing"

	"gotest.tools/v3/assert"
)

func TestReadNPCs(t *testing.T) {
	t.Parallel()

	var data bytes.Buffer

	word := func(n uint32) { assert.NilError(t, binary.Write(&data, binary.LittleEndian, n)) }
	text := func(s string) {
		word(uint32(len(s) + 1))
		data.WriteString(s)
		data.WriteByte(0)
	}
	put := binary.LittleEndian.PutUint32

	text(agentClassesMarker)
	word(2)

	for i, name := range []string{"First", "Villager"} {
		fixed := make([]byte, classRecordBytes)
		put(fixed, 1)
		fixed[dirCountOffset] = 1
		data.Write(fixed)
		text(name)
		data.Write(make([]byte, 0x118))
		text("")
		text("idle")
		word(uint32(42 + i))
	}

	text("AgentsV0.935 25-02-2002")
	word(0)
	word(2)
	word(0)

	for _, flags := range []uint32{0x100, 0} {
		text("new npc")
		word(1)

		body := make([]byte, 0x2e0-4)
		put(body, 672)
		put(body[4:], 448)
		put(body[0x24:], 1)
		put(body[0x220:], flags)
		put(body[0x280:], 2)
		data.Write(body)
		data.Write(make([]byte, 0x88))
		text("")
		text("Visitor")
		word(1)
	}

	text("EggsV0.935 25-02-2002")

	npcs, err := ReadNPCs(data.Bytes())
	assert.NilError(t, err)
	assert.DeepEqual(t, npcs, []NPC{{Name: "Visitor", X: 672, Y: 448, Region: 2, Idle: 43}})

	_, err = ReadNPCs(data.Bytes()[:data.Len()-100])
	assert.Assert(t, err != nil)
}
