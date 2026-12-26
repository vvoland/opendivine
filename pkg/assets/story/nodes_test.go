// SPDX-License-Identifier: GPL-3.0-only

package story

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"

	"gotest.tools/v3/assert"

	"grono.dev/opendivine/internal/testutils"
)

func TestDecodeNetwork(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	buf.Write(storyTablesFixture())

	words := func(values ...uint32) {
		assert.NilError(t, binary.Write(&buf, binary.LittleEndian, values))
	}

	words(2)
	buf.WriteByte(2) // Event
	words(1, 0)
	writeStoryString(&buf, "Enter")
	buf.WriteByte(1)
	words(1, 2, 0, 7) // One outgoing edge to the rule in goal 7.
	buf.WriteByte(7)  // Rule
	words(2, 0)
	writeStoryString(&buf, "")
	words(0, 0, 0)

	parent := buf.Len()

	words(1, 1)
	buf.Write(make([]byte, 17))
	words(1)
	writeStoryString(&buf, "")
	words(0xfffffff9) // Signed goal reference: -7.
	buf.WriteByte(0)
	words(42)
	words(1, 1) // One adaptor, ID 1.
	buf.Write([]byte{1, 0, '0'})
	words(1, 123)
	buf.Write([]byte{1, 0xff, 0})

	fixture := buf.Bytes()
	net, err := DecodeNetwork(bytes.NewReader(fixture))
	assert.NilError(t, err)
	assert.Equal(t, net.BytesRead, int64(len(fixture)))
	assert.DeepEqual(t, net.Nodes[0].Edges, []Edge{{Target: 2, Goal: 7}})
	assert.Equal(t, net.Nodes[1].Rule.Actions[0].Goal, int32(-7))
	assert.Equal(t, net.Adaptors[0].Constants[0].Value.Bits, uint32(123))

	_, err = DecodeNetwork(bytes.NewReader(fixture[:len(fixture)-1]))
	assert.Assert(t, err != nil)

	fixture[parent] = 2
	_, err = DecodeNetwork(bytes.NewReader(fixture))
	assert.ErrorContains(t, err, "mismatched input")
}

func TestJoramGreeting(t *testing.T) {
	t.Parallel()

	gamedata := testutils.TestGameData(t)
	f, err := os.Open(filepath.Join(gamedata, "main/startup/story.000"))
	assert.NilError(t, err)

	defer f.Close()

	s, err := Decode(f)
	assert.NilError(t, err)

	info, err := f.Stat()
	assert.NilError(t, err)
	assert.Equal(t, s.BytesRead, info.Size())
	assert.Equal(t, len(s.Databases), 680)
	assert.Equal(t, len(s.Goals), 478)

	var goal Goal

	for _, g := range s.Goals {
		if g.Name == "Joram" {
			goal = g
			break
		}
	}

	assert.Assert(t, goal.ID != 0)
	assert.Equal(t, len(goal.Parents), 0)
	assert.Equal(t, len(goal.Init), 19)
	assert.Equal(t, len(goal.Exit), 0)

	net := s.Network
	triggers := make(map[string]int)

	for _, event := range net.Nodes {
		for _, edge := range event.Edges {
			if edge.Goal != goal.ID {
				continue
			}

			triggers[event.Name]++
			node := net.Nodes[edge.Target-1]
			assert.Equal(t, node.Kind, NodeRule)
			input := node.Inputs[0]
			assert.Equal(t, input.Parent, event.ID)
			adaptor := net.Adaptors[input.Adaptor-1]
			actions := node.Rule.Actions

			if event.Name == "DialogEnds" || event.Name == "Dead" {
				want := "NPC_Joram"
				if event.Name == "DialogEnds" {
					want = "DIALOG_Yoram"
				}

				assert.Equal(t, len(adaptor.Constants), 1)
				assert.Equal(t, adaptor.Constants[0].Value.Text, want)
				assert.Assert(t, len(actions) > 0)
				assert.Equal(t, actions[len(actions)-1].Goal, int32(goal.ID))

				continue
			}

			assert.Equal(t, event.Name, "NpcEntersRegion")
			assert.Equal(t, event.Kind, NodeEvent)
			assert.Equal(t, len(adaptor.Constants), 2)
			assert.Equal(t, adaptor.Constants[0].Column, byte(0))
			assert.Equal(t, adaptor.Constants[0].Value.Text, "NPC_Hero")
			assert.Equal(t, adaptor.Constants[1].Column, byte(1))
			assert.Equal(t, adaptor.Constants[1].Value.Text, "REGION_table_joram")
			assert.DeepEqual(t, adaptor.Projection, []byte{0xff, 0xff})

			assert.Equal(t, len(actions), 2)
			assert.Equal(t, actions[0].Name, "Hold")
			assert.Equal(t, actions[0].Arguments[0].Value.Text, "NPC_Hero")
			assert.Equal(t, actions[1].Name, "SetAndStartDialog")
			assert.Equal(t, actions[1].Arguments[0].Value.Text, "NPC_Joram")
		}
	}

	assert.DeepEqual(t, triggers, map[string]int{"NpcEntersRegion": 1, "Dead": 1, "DialogEnds": 1})
}
