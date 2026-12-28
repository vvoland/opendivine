// SPDX-License-Identifier: GPL-3.0-only

package game

import "math/rand/v2"

type itemCondition struct {
	placement
	Carried          int // one-based inventory index, zero on the ground
	Prefix           string
	Current, Maximum int
}

func (g *Game) condition(in *objectInst) *itemCondition {
	b := &g.bag

	key := placement{g.region, in.ordinal}
	for i := range b.conditions {
		if b.conditions[i].placement == key {
			return &b.conditions[i]
		}
	}

	return nil
}

func (g *Game) placeEquipment(in *objectInst) {
	b := &g.bag

	eq := b.gear[in.ObjID]
	if eq.MaxDurability <= 1 || len(b.rules) == 0 || g.condition(in) != nil {
		return
	}

	level := 1
	if g.player.Startup != nil {
		level = g.player.Startup.Level
	}
	// 0x579750 selects durability modifiers only. 0x5788d0 weights the
	// eligible prefix records up to the hero's level.
	total := 0

	for _, r := range b.rules {
		if r.Level <= level {
			total += r.Weight
		}
	}

	if total == 0 {
		return
	}

	pick := rand.IntN(total)

	for _, r := range b.rules {
		if r.Level > level {
			continue
		}

		pick -= r.Weight
		if pick >= 0 {
			continue
		}
		// 0x577a60 rolls an inclusive adjustment. Small maxima clamp
		// current durability instead of rolling it again.
		maximum := max(1, eq.MaxDurability+r.Low+rand.IntN(r.High-r.Low+1))

		current := min(maximum, max(1, eq.Durability))
		if maximum > 3 {
			current = max(3, 1+rand.IntN(maximum))
		}

		key := placement{g.region, in.ordinal}
		b.conditions = append(b.conditions, itemCondition{key, 0, r.Prefix, current, maximum})

		return
	}
}
