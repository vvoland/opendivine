// SPDX-License-Identifier: GPL-3.0-only

package agentclass

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
)

// NPC is a placed, visible agent with a standing animation in apackedi.0.
// Name identifies the instance, not necessarily its animation class.
type NPC struct {
	Name               string
	X, Y, Region, Idle int
}

// ReadNPCs follows the class references in the startup Agents block.
// Both blocks have variable-size records (re_docs/formats/savegame.md).
func ReadNPCs(data []byte) ([]NPC, error) {
	start := bytes.Index(data, []byte(agentClassesMarker))
	if start < 4 {
		return nil, fmt.Errorf("agentclass: missing %s", agentClassesMarker)
	}

	r := startupReader{data: data[start-4:]}
	if r.text() != agentClassesMarker {
		return nil, errors.New("agentclass: invalid class marker")
	}

	count := r.word()
	if count > uint32(len(r.data)/classRecordBytes) {
		return nil, fmt.Errorf("agentclass: invalid class count %d", count)
	}

	idle := make([]int, count)
	for i := range idle {
		idle[i] = r.readClass()
		if r.err != nil {
			return nil, fmt.Errorf("agentclass: class %d: %w", i, r.err)
		}
	}

	if r.text() != "AgentsV0.935 25-02-2002" {
		return nil, errors.New("agentclass: missing Agents block")
	}

	r.take(4) // global ID counter
	count = r.word()
	r.take(4) // manager flags

	var npcs []NPC

	for i := range count {
		if r.text() != "new npc" {
			return nil, fmt.Errorf("agentclass: missing agent marker at slot %d", i)
		}

		tag := r.word()
		if tag == 0 {
			continue
		}

		if tag > 3 {
			return nil, fmt.Errorf("agentclass: unknown agent type %d at slot %d", tag, i)
		}

		npc, class, hidden := r.readAgent(tag)
		if r.err != nil {
			return nil, fmt.Errorf("agentclass: agent %d: %w", i, r.err)
		}

		if tag == 3 || hidden || class >= uint32(len(idle)) || idle[class] < 0 {
			continue
		}

		npc.Idle = idle[class]
		npcs = append(npcs, npc)
	}

	if r.text() != "EggsV0.935 25-02-2002" {
		return nil, errors.New("agentclass: invalid end of Agents block")
	}

	return npcs, nil
}

type startupReader struct {
	data []byte
	err  error
}

func (r *startupReader) take(n uint64) []byte {
	if r.err != nil || n > uint64(len(r.data)) {
		r.err = io.ErrUnexpectedEOF
		return nil
	}

	b := r.data[:n]
	r.data = r.data[n:]

	return b
}

func (r *startupReader) word() uint32 {
	if b := r.take(4); b != nil {
		return binary.LittleEndian.Uint32(b)
	}

	return 0
}

func (r *startupReader) text() string {
	return stripNul(string(r.take(uint64(r.word()))))
}

func (r *startupReader) stats(small bool) {
	size := uint64(0x118)
	if small {
		size = 0x88
	}

	if b := r.take(size); b != nil {
		r.take(20 * uint64(binary.LittleEndian.Uint32(b[0x78:])))
	}
}

func (r *startupReader) readClass() int {
	fixed := r.take(classRecordBytes)
	if fixed == nil {
		return -1
	}

	u32 := binary.LittleEndian.Uint32

	r.text() // class name
	r.stats(u32(fixed[0x11c:]) != 0)
	r.text() // alignment
	r.text() // animation set

	idle := -1

	for slot := range numAnimSlots {
		if u32(fixed[4*slot:]) == 0 {
			continue
		}

		ids := r.take(4 * uint64(fixed[dirCountOffset+slot]))
		if slot == 0 && len(ids) != 0 {
			// Use the last standing direction until facing is simulated.
			idle = int(int32(u32(ids[len(ids)-4:])))
		}
	}

	return idle
}

func (r *startupReader) readAgent(tag uint32) (NPC, uint32, bool) {
	// The saved body starts at this+4 (the vtable is omitted). Keep
	// offsets relative to the live object, as in the format notes.
	size := [...]uint64{0, 0x2e0, 0x304, 0x620}[tag]

	body := r.take(size - 4)
	if body == nil {
		return NPC{}, 0, false
	}

	field := func(off int) uint32 { return binary.LittleEndian.Uint32(body[off-4:]) }
	r.stats(field(0x28) != 0)
	r.text() // alignment
	npc := NPC{Name: r.text(), X: int(field(4)), Y: int(field(8)), Region: int(field(0x284))}

	class := r.word()
	if field(0x25c) != 0 {
		r.take(12) // cell
	}

	if field(0x2b4) != 0 {
		r.take(2 * uint64(uint16(field(0x2b8)))) // script tokens
	}

	if field(0x2b0) != 0 {
		r.text() // animation key
	}

	r.take(4 * uint64(field(0x2c4)))

	markers := r.take(4 * uint64(field(0x2d8)))
	for i := 0; i < len(markers); i += 4 {
		if binary.LittleEndian.Uint32(markers[i:]) != 0 {
			r.text() // loop label
			r.take(4)
		}
	}

	if tag >= 2 {
		r.take(4 * uint64(field(0x2f4)))
	}

	if tag == 3 {
		r.take(4) // hero class

		if r.word() != 0 {
			r.take(0x200)
			r.stats(false)
			r.text()
		}
	}

	return npc, class, field(0x224)&0x100 != 0
}
