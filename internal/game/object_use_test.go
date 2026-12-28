// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"encoding/binary"
	"testing"

	"gotest.tools/v3/assert"

	"grono.dev/opendivine/internal/game/character"
	"grono.dev/opendivine/pkg/assets/objects"
)

func TestUsePlacedTransform(t *testing.T) {
	t.Parallel()

	g := Game{catalog: &objects.Catalog{Entries: []objects.Object{
		{}, {FlagsA: objects.STransforms, SubValues: [16]byte{0, 2}}, {}, {},
	}}}
	// The live placement overrides the default destination, with a preceding light byte.
	var record [28]byte
	binary.LittleEndian.PutUint32(record[:], objects.SLight|objects.STransforms)
	record[4], record[6], record[26] = 1, 3, 1
	state, ok := objects.Placement(record[:], 0, 0, 0, 1)
	assert.Assert(t, ok)

	in := objectInst{ObjID: 1, ColliderIdx: -1, state: state}
	g.setObjectKind(&in)
	in.state.Flags |= objects.SLocked
	g.useObject(&in)
	assert.Equal(t, in.ObjID, 1)
	in.state.Flags &^= objects.SLocked
	g.useObject(&in)
	assert.Equal(t, in.ObjID, 3)
	assert.Assert(t, !in.Interactive)
}

func TestStrikeInStages(t *testing.T) {
	t.Parallel()

	g := Game{player: &character.Character{Combat: true}, catalog: &objects.Catalog{Entries: []objects.Object{
		{}, {BreakAnimationIndex: 2}, {BreakAnimationIndex: 3}, {FlagsA: objects.SLocked | objects.SClosed},
	}}}
	in := objectInst{ordinal: 1, ObjID: 1, ColliderIdx: -1}
	g.setObjectKind(&in)
	g.strike = &in
	g.stepStrike()
	assert.Equal(t, in.ObjID, 2)
	assert.Assert(t, in.state.Flags&objects.SBroken == 0)

	restored := objectInst{ordinal: 1, ObjID: 1, ColliderIdx: -1}
	g.restoreObject(&restored, g.changedObjects[placement{0, 1}])
	g.setObjectKind(&restored)
	assert.Equal(t, restored.ObjID, 2)
	g.strike = &restored
	g.stepStrike()
	assert.Equal(t, restored.ObjID, 3)
	assert.Equal(t, restored.state.Flags, uint32(objects.SBroken))
	assert.Assert(t, !g.canStrike(&restored))
}
