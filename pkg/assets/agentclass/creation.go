// SPDX-License-Identifier: GPL-3.0-only

package agentclass

import (
	"grono.dev/opendivine/pkg/assets/assetid"
	"grono.dev/opendivine/pkg/skill"
)

// HeroStats holds attributes and derived values for a new or saved hero.
type HeroStats struct {
	Name                                                                    string
	Level, HP, MaxHP, Mana, MaxMana                                         int
	Strength, Dexterity, Intelligence, Stamina, MaxStamina                  int
	Experience, Offense, Defense                                            int
	LightningResistance, PoisonResistance, FireResistance, SpiritResistance int
}

// Origin is a choice on the new game screen.
type Origin struct {
	Class          string
	Stats          HeroStats
	Skills         [2]skill.ID
	Portraits      []int // CPacked.3 portrait cells
	StageX, StageY int   // anchor on the 1024x768 backdrop
	Tracks         assetid.HeroTracks
}

// Origins returns fresh hero templates in text.cmp biography order, not
// left-to-right stage order. Only the starting stats are shared by class.
func Origins() []Origin {
	warrior := HeroStats{
		Strength: 15, Dexterity: 10, Intelligence: 10, MaxStamina: 10,
		MaxHP: 60, MaxMana: 30, Offense: 8, Defense: 6,
	}
	mage := HeroStats{
		Strength: 10, Dexterity: 10, Intelligence: 15, MaxStamina: 10,
		MaxHP: 40, MaxMana: 90, Offense: 6, Defense: 6,
	}
	survivor := HeroStats{
		Strength: 10, Dexterity: 15, Intelligence: 10, MaxStamina: 10,
		MaxHP: 50, MaxMana: 40, Offense: 10, Defense: 12,
	}

	origins := []Origin{
		{
			Class: "warm", Stats: warrior,
			Skills: [2]skill.ID{skill.IncreasedDamage, skill.Sword},
			StageX: 210, StageY: 254,
		},
		{
			Class: "wizm", Stats: mage,
			Skills: [2]skill.ID{skill.SummonRats, skill.Meteorstrike},
			StageX: 371, StageY: 252,
		},
		{
			Class: "surm", Stats: survivor,
			Skills: [2]skill.ID{skill.Backstabbing, skill.Merchant},
			StageX: 0, StageY: 182,
		},
		{
			Class: "warf", Stats: warrior,
			Skills: [2]skill.ID{skill.IncreasedRange, skill.Repair},
			StageX: 677, StageY: 252,
		},
		{
			Class: "wizf", Stats: mage,
			Skills: [2]skill.ID{skill.Meteorstrike, skill.Bless},
			StageX: 854, StageY: 259,
		},
		{
			Class: "surf", Stats: survivor,
			Skills: [2]skill.ID{skill.Identify, skill.Lockpick},
			StageX: 535, StageY: 264,
		},
	}
	for i := range origins {
		o := &origins[i]
		art := assetid.Hero(o.Class)
		o.Portraits, o.Tracks = art.Portraits, art.Tracks

		s := &o.Stats
		s.Level = 1
		s.HP, s.Mana, s.Stamina = s.MaxHP, s.MaxMana, s.MaxStamina
	}

	return origins
}
