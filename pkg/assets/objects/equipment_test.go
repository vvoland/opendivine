// SPDX-License-Identifier: GPL-3.0-only

//go:build gamedata

package objects

import (
	"os"
	"testing"

	"gotest.tools/v3/assert"
)

func TestEquipmentRegistry(t *testing.T) {
	t.Parallel()

	f, err := os.Open("../../../gamedata/static/objects.000")
	assert.NilError(t, err)

	defer f.Close()

	catalog, err := Decode(f)
	assert.NilError(t, err)
	global, err := os.Open("../../../gamedata/dat/global.cmp")
	assert.NilError(t, err)

	defer global.Close()

	gear, err := catalog.ReadEquipment(global)
	assert.NilError(t, err)

	for i, obj := range catalog.Entries {
		_, found := gear[i]
		assert.Equal(t, found, obj.HasS(SItemClass), "class %d (%s)", i, obj.Name)
	}

	assert.Equal(t, gear[279], Equipment{Slot: "Weapon", Handle: 5, WeaponType: "Sword", Durability: 9, MaxDurability: 9, Image: 5, Hands: 1, Strength: 10, Dexterity: 10, Dice: 1, Sides: 9, Add: 5})
	assert.Equal(t, gear[250].Slot, "Armor")
	// The catalogue label is Metal Shield, but handle 114 links to Round Shield.
	shield := gear[274]
	assert.Equal(t, shield.Handle, uint16(114))
	assert.Equal(t, shield.Slot, "Shield")
	assert.Equal(t, shield.Image, uint16(46))
	assert.Equal(t, shield.Strength, 25)
	assert.Equal(t, shield.ArmorClass, 100)
	assert.Equal(t, gear[6852].Image, uint16(168))
	t.Logf("%d equipment classes", len(gear))
}
