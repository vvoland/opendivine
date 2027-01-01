// SPDX-License-Identifier: GPL-3.0-only

// Package assetid names the numeric references in the game's asset banks.
// Name fixed resource IDs here rather than in gameplay code.
// Read IDs supplied by story rules or interface layouts from those records.
package assetid

// HeroIntroductions maps hero classes to clips in the localized voice.cmp.
var HeroIntroductions = map[string]string{
	"warm": "voice/i1.ogg",
	"warf": "voice/i2.ogg",
	"surm": "voice/i3.ogg",
	"surf": "voice/i4.ogg",
	"wizm": "voice/i5.ogg",
	"wizf": "voice/i6.ogg",
}

// HeroSelectionEffects maps hero classes to stage sounds in dat/sound.cmp.
var HeroSelectionEffects = map[string]string{
	"warm": "wav/UserInterface2/MWar.wav",
	"warf": "wav/UserInterface2/Fwar.wav",
	"surm": "wav/UserInterface2/Msur.wav",
	"surf": "wav/UserInterface2/Fsur.wav",
	"wizm": "wav/UserInterface2/Mwiz.wav",
	"wizf": "wav/UserInterface2/Fwiz.wav",
}

// CPacked image lists.
const (
	Objects            = 0
	Floors             = 2
	PortraitsAndSkills = 3
	Controls           = 8
	CharacterStage     = 12
)

// Gold is the object class for currency in the object catalogue.
const Gold = 773

// APacked animation lists.
const (
	ObjectAnimations    = 1
	CharacterAnimations = 6
)

// Controls pointer.
const CursorDefault = 139

// CharacterStage cells.
const StageBackdrop = 3

// Controls cells. Each button starts a run of four states.
const (
	EasierButton       = 201
	HarderButton       = 205
	CancelButton       = 241
	ConfirmButton      = 472
	PrevPortraitButton = 492
	NextPortraitButton = 496
	NameField          = 500
)

const (
	ButtonNormal = iota
	ButtonHovered
	ButtonPressed
	ButtonDisabled
)

// First string IDs of consecutive groups in the text.cmp interface table.
const (
	BiographyLabel  = 198
	ClassLabel      = 210
	AttributeLabel  = 216
	DifficultyLabel = 304
)

// Individual messages in the text.cmp interface table (group 10000).
const (
	InsufficientGoldLabel = 646
	HealingCostLabel      = 675
)

// Font filenames under fonts/.
const (
	FontGold   = "fontgo2.fnt"
	FontNormal = "fontn2.fnt"
	FontBlue   = "fontb2.fnt"
	FontRed    = "fontred2.fnt"
)

const (
	TrackIdle = iota
	TrackHover
	TrackApproach
	TrackSelected
	TrackReturn
	TrackCount
)

// HeroTracks maps stage poses to animation IDs, which need not be adjacent.
type HeroTracks [TrackCount]int

// HeroArt pairs portrait cells with stage animations.
type HeroArt struct {
	Portraits []int
	Tracks    HeroTracks
}

// Hero looks up character creation artwork by the static/heroes class name.
func Hero(class string) HeroArt {
	switch class {
	case "warm":
		return HeroArt{
			Portraits: MaleWarriorPortraits,
			Tracks: HeroTracks{
				MaleWarriorIdle, MaleWarriorHover, MaleWarriorApproach,
				MaleWarriorSelected, MaleWarriorReturn,
			},
		}
	case "wizm":
		return HeroArt{
			Portraits: MaleMagePortraits,
			Tracks: HeroTracks{
				MaleMageIdle, MaleMageHover, MaleMageApproach,
				MaleMageSelected, MaleMageReturn,
			},
		}
	case "surm":
		return HeroArt{
			Portraits: MaleSurvivorPortraits,
			Tracks: HeroTracks{
				MaleSurvivorIdle, MaleSurvivorHover, MaleSurvivorApproach,
				MaleSurvivorSelected, MaleSurvivorReturn,
			},
		}
	case "warf":
		return HeroArt{
			Portraits: FemaleWarriorPortraits,
			Tracks: HeroTracks{
				FemaleWarriorIdle, FemaleWarriorHover, FemaleWarriorApproach,
				FemaleWarriorSelected, FemaleWarriorReturn,
			},
		}
	case "wizf":
		return HeroArt{
			Portraits: FemaleMagePortraits,
			Tracks: HeroTracks{
				FemaleMageIdle, FemaleMageHover, FemaleMageApproach,
				FemaleMageSelected, FemaleMageReturn,
			},
		}
	case "surf":
		return HeroArt{
			Portraits: FemaleSurvivorPortraits,
			Tracks: HeroTracks{
				FemaleSurvivorIdle, FemaleSurvivorHover, FemaleSurvivorApproach,
				FemaleSurvivorSelected, FemaleSurvivorReturn,
			},
		}
	}

	return HeroArt{}
}
