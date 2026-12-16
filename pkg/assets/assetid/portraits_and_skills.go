// SPDX-License-Identifier: GPL-3.0-only

package assetid

import "grono.dev/opendivine/pkg/skill"

// SkillIcons maps skill IDs to CPacked.3 cells.
// Treat as read-only.
var SkillIcons = map[skill.ID]int{
	skill.SummonRats:      34,
	skill.Meteorstrike:    40,
	skill.Bless:           46,
	skill.Lockpick:        53,
	skill.Backstabbing:    55,
	skill.Merchant:        73,
	skill.Identify:        82,
	skill.Sword:           585,
	skill.IncreasedRange:  593,
	skill.IncreasedDamage: 602,
	skill.Repair:          608,
}

// CPacked.3: shared portrait cells in selector order. Treat as read-only.
var (
	MaleSurvivorPortraits   = []int{1047, 1048, 1049, 1050}
	MaleWarriorPortraits    = []int{1051, 1052, 1053, 1054, 1055}
	MaleMagePortraits       = []int{1056, 1057, 1058, 1059}
	FemaleSurvivorPortraits = []int{1060, 1061, 1062, 1063}
	FemaleWarriorPortraits  = []int{1064, 1065, 1066, 1067, 1068}
	FemaleMagePortraits     = []int{1069, 1070, 1071, 1072}
)
