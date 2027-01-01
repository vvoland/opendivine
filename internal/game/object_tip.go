// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"fmt"
	"strings"

	"grono.dev/opendivine/pkg/assets/assetid"
	"grono.dev/opendivine/pkg/assets/objects"
)

// Text IDs from 0x58c534 and base recuperation ticks from 0x57a220,
// before weapon mastery and speed modifiers.
var weaponTips = map[string]struct {
	label    uint32
	recovery int
}{
	"Sword":    {assetid.SwordLabel, 10},
	"Mace":     {assetid.MaceLabel, 10},
	"Axe":      {assetid.AxeLabel, 15},
	"Hammer":   {assetid.HammerLabel, 20},
	"Spear":    {assetid.SpearLabel, 12},
	"Bow":      {assetid.BowLabel, 15},
	"Crossbow": {assetid.CrossbowLabel, 20},
	"Dagger":   {assetid.DaggerLabel, 5},
	"Staff":    {assetid.StaffLabel, 10},
}

type tipRow struct {
	text string
	font *plateFont
}

func (g *Game) carriedTip(stack itemStack) []tipRow {
	b := &g.bag

	var condition *itemCondition

	for i := range b.conditions {
		if b.conditions[i].Carried == stack.index+1 {
			condition = &b.conditions[i]
			break
		}
	}

	return g.itemTip(&objectInst{ObjID: stack.class}, condition, stack.count, true)
}

// The world hover formatter (div.exe 0x58a720) uses localized equipment
// names for linked gear and localized object names for ordinary objects.
func (g *Game) objectTip(in *objectInst) []tipRow {
	return g.itemTip(in, g.condition(in), 1, true)
}

func (g *Game) itemTip(in *objectInst, condition *itemCondition, count int, detailed bool) []tipRow {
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

	if count > 1 {
		title = fmt.Sprintf("%s (%d)", title, count)
	}

	if condition != nil {
		title = condition.Prefix + " " + title
		eq.Durability, eq.MaxDurability = condition.Current, condition.Maximum
	}

	lines := []tipRow{{title, &a.normal}}
	addLabel := func(id uint32, args ...any) {
		// The original formatter passes a font byte with each localized row.
		format := strings.TrimPrefix(a.labels[id], `\n\r%c`)
		if format == "" {
			return
		}

		font := &a.small

		switch id {
		case assetid.ArmorLabel, assetid.WeaponDamageLabel, assetid.RecoveryTimeLabel, assetid.ArmorCoverageLabel:
			font = &a.magic
		case assetid.ContainerItemsLabel, assetid.ContainerItemLabel:
			font = &a.yellow
		case assetid.LockedLabel:
			font = &a.health
		case assetid.RequiredAgilityLabel, assetid.RequiredStrengthLabel:
			if !g.meetsRequirements(eq) {
				font = &a.health
			}
		}

		lines = append(lines, tipRow{fmt.Sprintf(format, args...), font})
	}
	weight := uint64(obj.Weight) * uint64(count)

	if gear {
		if eq.MaxDurability > 0 {
			addLabel(assetid.DurabilityLabel, eq.Durability, eq.MaxDurability)
		}

		if obj.Weight != 0 {
			addLabel(assetid.EquipmentWeightLabel, weight)
		}

		if !detailed {
			return lines
		}

		if eq.ArmorClass > 0 {
			addLabel(assetid.ArmorLabel, eq.ArmorClass)
			// Armor coverage by equipment slot (0x6542c0).
			coverage := [...]int{20, 0, 25, 0, 30, 0, 0, 10, 5, 5, 5}
			if slot := int(obj.SubValues[0]); obj.FlagsA&3 == 2 && slot < len(coverage) {
				addLabel(assetid.ArmorCoverageLabel, coverage[slot])
			}
		}

		if eq.Dice > 0 {
			addLabel(assetid.WeaponDamageLabel, eq.Dice+eq.Add, eq.Dice*eq.Sides+eq.Add)
		}

		if weapon, ok := weaponTips[eq.WeaponType]; ok {
			addLabel(assetid.RecoveryTimeLabel, weapon.recovery)

			if eq.Backstab {
				lines = append(lines, tipRow{a.labels[assetid.BackstabLabel] + "(1)", &a.title})
			}

			lines = append(lines, tipRow{strings.TrimPrefix(a.labels[assetid.WeaponTypeLabel], `\n\r%c`) + a.labels[weapon.label], &a.title})
		}

		if eq.Dexterity > 0 {
			addLabel(assetid.RequiredAgilityLabel, eq.Dexterity)
		}

		if eq.Strength > 0 {
			addLabel(assetid.RequiredStrengthLabel, eq.Strength)
		}

		return lines
	}

	locked := in.locked()
	if c := in.contents; c != nil {
		if !locked {
			switch c.Count {
			case 0:
				addLabel(assetid.EmptyContainerLabel)
			case 1:
				addLabel(assetid.ContainerItemLabel, c.Count)
			default:
				addLabel(assetid.ContainerItemsLabel, c.Count)
			}
		}

		if obj.HasS(objects.SMove) {
			addLabel(assetid.ContainerWeightLabel, weight+c.Weight)
		}
	} else if obj.Weight != 0 && obj.HasS(objects.SMove) {
		addLabel(assetid.ObjectWeightLabel, weight)
	}

	if locked {
		addLabel(assetid.LockedLabel)
	}

	return lines
}
