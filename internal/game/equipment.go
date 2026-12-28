// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"slices"

	"grono.dev/opendivine/internal/game/character"
	"grono.dev/opendivine/pkg/assets/objects"
)

// Original slot order, including two interchangeable Ring slots.
var equipSlots = [...]string{"Helmet", "Necklace", "Armor", "Weapon", "Shield", "Ring", "Ring 2", "Leg", "Belt", "Boots", "Gloves"}

func (g *Game) meetsRequirements(eq objects.Equipment) bool {
	s := g.player.Startup
	return s != nil && s.Strength >= eq.Strength && s.Dexterity >= eq.Dexterity
}

func (g *Game) equip(slot string, index int) bool {
	b := &g.bag
	if index < 0 || index >= len(b.items) || !slices.Contains(equipSlots[:], slot) {
		return false
	}

	eq := b.gear[b.items[index]]

	secondRing := slot == "Ring 2" && eq.Slot == "Ring"
	if eq.Slot != slot && !secondRing {
		return false
	}

	if !g.meetsRequirements(eq) {
		return false
	}

	if b.isWorn(index) {
		return false
	}

	if b.worn == nil {
		b.worn = make(map[string]int)
	}

	b.worn[slot] = index

	g.refreshAppearance()
	g.refreshBag()

	return true
}

func (g *Game) unequip(slot string) {
	delete(g.bag.worn, slot)
	g.refreshAppearance()
	g.refreshBag()
}

func (b *inventory) isWorn(index int) bool {
	for _, worn := range b.worn {
		if worn == index {
			return true
		}
	}

	return false
}

func (g *Game) equipItem(index int, replace bool) {
	b := &g.bag
	slot := b.gear[b.items[index]].Slot

	_, occupied := b.worn[slot]
	if slot == "Ring" && occupied {
		if _, right := b.worn["Ring 2"]; !right {
			slot, occupied = "Ring 2", false
		}
	}

	if slot != "" && (replace || !occupied) {
		g.equip(slot, index)
	}
}

func (g *Game) refreshBag() {
	if len(g.bag.plates) != 0 {
		g.bag.groupItems(g.catalog)
		g.showTab(g.bag.tab)
	}
}

func (g *Game) refreshAppearance() {
	b := &g.bag

	var eq character.CharacterEquipment

	for slot, idx := range b.worn {
		class := b.items[idx]

		code := g.catalog.Entries[class].ClothingCode
		if code == "" || code == "none" {
			continue
		}

		switch slot {
		case "Helmet":
			eq.Helmet = code[0]
		case "Armor":
			eq.Torso = code[0]
		case "Leg":
			eq.Legs = code[0]
		case "Shield":
			eq.Shield = code[0]
		case "Weapon":
			if len(code) >= 3 {
				eq.Weapon, eq.WeaponSub, eq.WeaponCls = code[0], code[1], code[2]
				eq.WeaponHand = b.gear[class].Hands
			}
		}
	}
	// A two-handed weapon hides the shield without removing it (clothing.md).
	if eq.WeaponHand == 2 {
		eq.Shield = 0
	}

	g.player.Equip = eq
}

func (g *Game) setCombat(enabled bool) {
	if g.player.Combat == enabled {
		return
	}

	g.player.Combat = enabled
	if !g.player.Moving && !g.player.PinAnim && g.player.ForceSlot < 0 {
		g.player.Step(0, 0, false)
	}
}
