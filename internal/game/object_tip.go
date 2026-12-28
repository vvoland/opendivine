// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"fmt"
	"slices"
	"strings"

	"grono.dev/opendivine/pkg/assets/objects"
)

// Text IDs from 0x58c534 and base recuperation ticks from 0x57a220,
// before weapon mastery and speed modifiers.
var weaponTips = map[string]struct {
	label    uint32
	recovery int
}{
	"Sword": {636, 10}, "Mace": {637, 10}, "Axe": {638, 15},
	"Hammer": {639, 20}, "Spear": {640, 12}, "Bow": {641, 15},
	"Crossbow": {642, 20}, "Dagger": {644, 5}, "Staff": {645, 10},
}

type tipRow struct {
	text string
	font *plateFont
}

func (g *Game) carriedTip(stack itemStack) []tipRow {
	b := &g.bag

	index := slices.Index(b.items, stack.class)
	if i, ok := b.worn[b.wornSlot(stack.class)]; ok {
		index = i
	}

	var condition *itemCondition

	for i := range b.conditions {
		if b.conditions[i].Carried > 0 && b.conditions[i].Carried == index+1 {
			condition = &b.conditions[i]
			break
		}
	}

	return g.itemTip(&objectInst{ObjID: stack.class}, condition, stack.count)
}

// The world hover formatter (div.exe 0x58a720) uses localized equipment
// names for linked gear and localized object names for ordinary objects.
func (g *Game) objectTip(in *objectInst) []tipRow {
	return g.itemTip(in, g.itemCondition(in), 1)
}

func (g *Game) itemTip(in *objectInst, condition *itemCondition, count int) []tipRow {
	if g.catalog == nil || in.ObjID < 0 || in.ObjID >= len(g.catalog.Entries) {
		return nil
	}

	a := g.bag.art
	obj := &g.catalog.Entries[in.ObjID]
	eq, gear := g.bag.gear[in.ObjID]

	title := a.objectNames[uint32(in.ObjID)]
	if gear && a.equipmentNames[uint32(eq.Handle)] != "" {
		title = a.equipmentNames[uint32(eq.Handle)]
	}

	if title == "" {
		title = obj.Name
	}

	if title == "" {
		return nil
	}

	if condition != nil {
		title = condition.Prefix + " " + title
		eq.Durability, eq.MaxDurability = condition.Current, condition.Maximum
	}

	lines := []tipRow{{title, &a.normal}}
	add := func(id uint32, args ...any) {
		// The original formatter passes a font byte with each localized row.
		format := strings.TrimPrefix(a.labels[id], `\n\r%c`)
		if format == "" {
			return
		}

		font := &a.small

		switch id {
		case 404, 405, 440, 748:
			font = &a.magic
		case 51, 52:
			font = &a.yellow
		case 56:
			font = &a.health
		case 46, 47:
			if !g.meetsRequirements(eq) {
				font = &a.health
			}
		}

		lines = append(lines, tipRow{fmt.Sprintf(format, args...), font})
	}
	weight := uint64(obj.Weight) * uint64(count)

	if gear {
		if eq.MaxDurability > 0 {
			add(401, eq.Durability, eq.MaxDurability)
		}

		if obj.Weight != 0 {
			add(402, weight)
		}

		if eq.ArmorClass > 0 {
			add(404, eq.ArmorClass)
			// Armor coverage by equipment slot (0x6542c0).
			coverage := [...]int{20, 0, 25, 0, 30, 0, 0, 10, 5, 5, 5}
			if slot := int(obj.SubValues[0]); obj.FlagsA&3 == 2 && slot < len(coverage) {
				add(748, coverage[slot])
			}
		}

		if eq.Dice > 0 {
			add(405, eq.Dice+eq.Add, eq.Dice*eq.Sides+eq.Add)
		}

		if weapon, ok := weaponTips[eq.WeaponType]; ok {
			add(440, weapon.recovery)

			if eq.Backstab {
				lines = append(lines, tipRow{a.labels[664] + "(1)", &a.title})
			}

			lines = append(lines, tipRow{strings.TrimPrefix(a.labels[43], `\n\r%c`) + a.labels[weapon.label], &a.title})
		}

		if eq.Dexterity > 0 {
			add(46, eq.Dexterity)
		}

		if eq.Strength > 0 {
			add(47, eq.Strength)
		}

		return lines
	}

	locked := in.Locked
	if c := in.contents; c != nil {
		locked = c.Locked
		if !locked {
			switch c.Count {
			case 0:
				add(50)
			case 1:
				add(52, c.Count)
			default:
				add(51, c.Count)
			}
		}

		if obj.HasS(objects.SMove) {
			add(54, weight+c.Weight)
		}
	} else if obj.Weight != 0 && obj.HasS(objects.SMove) {
		add(55, weight)
	}

	if locked {
		add(56)
	}

	return lines
}
