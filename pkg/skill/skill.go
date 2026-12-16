// SPDX-License-Identifier: GPL-3.0-only

// Package skill identifies character skills.
package skill

// ID preserves the game's spelling and capitalization.
type ID string

const (
	SummonRats      ID = "Summonrats"
	Meteorstrike    ID = "Meteorstrike"
	Bless           ID = "Bless"
	Lockpick        ID = "Lockpick"
	Backstabbing    ID = "Backstabbing"
	Merchant        ID = "Merchant"
	Identify        ID = "Identify"
	Sword           ID = "Sword"
	IncreasedRange  ID = "IncreasedRange"
	IncreasedDamage ID = "IncreasedDamage"
	Repair          ID = "Repair"
)
