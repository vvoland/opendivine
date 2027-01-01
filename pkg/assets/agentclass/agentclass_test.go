// SPDX-License-Identifier: GPL-3.0-only

package agentclass

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"

	"gotest.tools/v3/assert"
	"gotest.tools/v3/assert/cmp"
	"grono.dev/opendivine/internal/testutils"
)

func TestReadHero(t *testing.T) {
	gamedata := testutils.TestGameData(t)
	f, err := os.Open(filepath.Join(gamedata, "main/startup/data.000"))
	assert.NilError(t, err)

	defer f.Close()

	c, err := ReadHero(f)
	assert.NilError(t, err)
	assert.Check(t, cmp.Equal(c.Name, "Hero"))
	assert.Assert(t, c.Startup != nil)
	assert.Equal(t, c.Startup.Offense, 8)
	assert.Equal(t, c.Startup.Defense, 6)
	t.Logf("startup: %+v", *c.Startup)

	want := [numAnimSlots]uint8{
		20, 20, 20, 20, 5, 20, 20, 0, 20, 20, 0, 20, 20, 20, 0, 0, 20, 20, 20,
	}
	assert.Check(t, cmp.DeepEqual(c.DirCounts, want))
}

func TestHeroResistances(t *testing.T) {
	t.Parallel()
	// The installed hero starts with four zeros, masking swapped fields.
	word := binary.LittleEndian.AppendUint32
	data := word(nil, uint32(len(agentsMarker)+1))
	data = append(data, agentsMarker+"\x00"...)
	data = word(word(word(data, 0), 1), 0)
	data = append(word(data, 8), "new npc\x00"...)
	data = append(word(data, 3), make([]byte, 0x620-4)...)

	stats := make([]byte, 0x118)
	for i, value := range []int32{12, -4, 20, 7} {
		binary.LittleEndian.PutUint32(stats[0x24+4*i:], uint32(value))
	}

	data = append(data, stats...)
	data = append(word(word(data, 0), 4), "Ada\x00"...)
	s := heroStats(data)
	assert.Assert(t, s != nil)
	assert.Equal(t, s.Name, "Ada")
	assert.Equal(t, s.LightningResistance, 12)
	assert.Equal(t, s.PoisonResistance, -4)
	assert.Equal(t, s.FireResistance, 20)
	assert.Equal(t, s.SpiritResistance, 7)
}
