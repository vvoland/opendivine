// SPDX-License-Identifier: GPL-3.0-only

package agentclass

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"slices"
)

const agentsMarker = "AgentsV0.935 25-02-2002"

func heroStats(data []byte) *HeroStats {
	start := bytes.Index(data, []byte(agentsMarker))
	if start < 4 {
		return nil
	}

	r := startupReader{data: data[start-4:]}
	if r.text() != agentsMarker {
		return nil
	}

	r.word() // global ID
	count := r.word()
	r.word() // flags
	// The hero occupies agent slot zero. Don't substitute another actor.
	if count == 0 || r.text() != "new npc" || r.word() != 3 {
		return nil
	}

	body := r.take(0x620 - 4)
	if body == nil || binary.LittleEndian.Uint32(body[0x28-4:]) != 0 {
		return nil // short stats have no player attributes
	}

	b := r.stats(false)
	r.text() // alignment

	name := r.text()
	if r.err != nil {
		return nil
	}

	// Serialized CStats omits the vtable (re_docs/stats.md).
	field := func(off int) int { return int(int32(binary.LittleEndian.Uint32(b[off-4:]))) }

	return &HeroStats{
		Name: name, Level: field(0x1c), Experience: field(0x94),
		HP: field(4), Mana: field(8), MaxHP: field(12), MaxMana: field(16),
		Offense: field(0x14), Defense: field(0x18),
		LightningResistance: field(0x28), PoisonResistance: field(0x2c),
		FireResistance: field(0x30), SpiritResistance: field(0x34),
		Strength: field(0x80), Dexterity: field(0x84), Intelligence: field(0x88), Stamina: field(0x8c), MaxStamina: field(0x90),
	}
}

// NPC is a placed agent with a standing animation in apackedi.0.
// Name identifies the instance, not necessarily its animation class.
type NPC struct {
	Name               string
	X, Y, Region       int
	ID, WalkSpeed      int
	Portrait           int // CPacked.3 cell
	Sight              int
	Hidden             bool
	Running, CannotRun bool
	Actions            [numAnimSlots][]int // north through west to south; mirror for east
	Playback           [numAnimSlots]byte
	Program            []uint16
	PC, Loop           int
}

// ReadNPCs follows the class references in the startup Agents block.
// Both blocks have variable-size records (re_docs/formats/savegame.md).
func ReadNPCs(data []byte) ([]NPC, error) {
	return ReadAgents(data, nil)
}

// ReadAgents also reports the hero's base sight in grid cells.
func ReadAgents(data []byte, heroSight *int) ([]NPC, error) {
	var hero NPC

	npcs, err := ReadAgentsWithHero(data, &hero)
	if heroSight != nil && hero.Name != "" {
		*heroSight = hero.Sight
	}

	return slices.DeleteFunc(npcs, func(n NPC) bool { return n.Hidden }), err
}

// ReadAgentsWithHero retains the player's scripted frames and hidden actors
// that scripts can reveal later.
func ReadAgentsWithHero(data []byte, hero *NPC) ([]NPC, error) {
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

	classes := make([]npcClass, count)
	for i := range classes {
		classes[i] = r.readClass()
		if r.err != nil {
			return nil, fmt.Errorf("agentclass: class %d: %w", i, r.err)
		}
	}

	if r.text() != agentsMarker {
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

		if tag == 3 && npc.Name == "Hero" && hero != nil {
			*hero = npc
		}

		if tag == 3 || class >= uint32(len(classes)) || len(classes[class].actions[0]) == 0 {
			continue
		}

		npc.Hidden = hidden
		npc.Actions, npc.Playback = classes[class].actions, classes[class].playback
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

// ScriptFrames resolves story action names to numeric program markers.
func ScriptFrames(data []byte) (map[string]int, error) {
	return nameTable(data, "NpcScriptFrames")
}

func nameTable(data []byte, marker string) (map[string]int, error) {
	start := bytes.Index(data, []byte(marker+"\x00"))
	if start < 8 {
		return nil, fmt.Errorf("agentclass: missing %s", marker)
	}

	r := startupReader{data: data[start-8:]}

	count := r.word()
	if r.text() != marker || count > uint32(len(r.data)/16) {
		return nil, fmt.Errorf("agentclass: invalid %s", marker)
	}

	r.take(4 * uint64(count)) // serialized pointer array

	frames := make(map[string]int)

	for i := range count {
		name := r.text()
		id := r.word()
		r.take(4) // global string ID

		if r.err != nil || id != i {
			return nil, fmt.Errorf("agentclass: invalid %s entry %d", marker, i)
		}

		frames[name] = int(id)
	}

	return frames, nil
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

func (r *startupReader) stats(small bool) []byte {
	size := uint64(0x118)
	if small {
		size = 0x88
	}

	b := r.take(size)
	if b != nil {
		r.take(20 * uint64(binary.LittleEndian.Uint32(b[0x78:])))
	}

	return b
}

type npcClass struct {
	actions  [numAnimSlots][]int
	playback [numAnimSlots]byte
}

func (r *startupReader) readClass() npcClass {
	var animations npcClass

	fixed := r.take(classRecordBytes)
	if fixed == nil {
		return animations
	}

	u32 := binary.LittleEndian.Uint32

	r.text() // class name
	r.stats(u32(fixed[0x11c:]) != 0)
	r.text() // alignment
	r.text() // animation set

	for slot := range numAnimSlots {
		animations.playback[slot] = fixed[0x88+4*slot]
		if u32(fixed[4*slot:]) == 0 {
			continue
		}

		ids := r.take(4 * uint64(fixed[dirCountOffset+slot]))
		for i := 0; i < len(ids); i += 4 {
			animations.actions[slot] = append(animations.actions[slot], int(int32(u32(ids[i:]))))
		}
	}

	return animations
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
	stats := r.stats(field(0x28) != 0)
	r.text() // alignment
	npc := NPC{Name: r.text(), X: int(field(4)), Y: int(field(8)), Region: int(field(0x284))}

	// The dialogue plate reads a signed word at agent+0x80 (div.exe 0x51c4d6).
	npc.Portrait = int(int16(field(0x80)))

	npc.ID = int(uint16(field(0x214)))
	if stats != nil {
		npc.Sight = int(binary.LittleEndian.Uint32(stats[0x20:]))
	}

	npc.WalkSpeed = int(body[0x217-4])
	// The live speed byte already includes the running multiplier (0x4283b0).
	npc.Running = field(0x220)&0x08000000 != 0

	npc.CannotRun = field(0x220)&0x40000000 != 0
	if npc.Running {
		npc.WalkSpeed /= 2
	}

	class := r.word()
	if field(0x25c) != 0 {
		r.take(12) // cell
	}

	if field(0x2b4) != 0 {
		// The saved script cursor and loop point count words, not bytes.
		npc.PC = int(field(0x2b8) >> 16)
		npc.Loop = int(uint16(field(0x2bc)))

		program := r.take(2 * uint64(uint16(field(0x2b8))))
		for i := 0; i < len(program); i += 2 {
			npc.Program = append(npc.Program, binary.LittleEndian.Uint16(program[i:]))
		}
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
