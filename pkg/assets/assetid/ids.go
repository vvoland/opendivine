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
	NPCs               = 1
	Floors             = 2
	PortraitsAndSkills = 3
	Equipment          = 5
	Controls           = 8
	CharacterStage     = 12
)

// Gold is the object class for currency in the object catalogue.
const Gold = 773

// VoidTile is the black floor tile.
// Tile zero is dirt.
const VoidTile = 274

// APacked animation lists.
const (
	NPCAnimations       = 0
	ObjectAnimations    = 1
	CharacterAnimations = 6
)

// Controls pointer.
const CursorDefault = 139

// Controls backgrounds and energy bar fills.
const (
	EquipmentBackdrop = 2
	HealthFill        = 137
	ManaFill          = 138
	ExperienceFill    = 182
	StaminaFill       = 184
	StatusBackdrop    = 186
)

// CharacterStage cells.
const StageBackdrop = 3

// Controls cells. Each button starts a run of four states.
const (
	EasierButton       = 201
	HarderButton       = 205
	CancelButton       = 241
	CombatButton       = 415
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

// Character sheet labels in the text.cmp interface table (group 10000).
const (
	StrengthLabel            = 222
	AgilityLabel             = 223
	IntelligenceLabel        = 224
	ConstitutionLabel        = 225
	VitalityLabel            = 226
	MagicLabel               = 227
	WarriorLevelLabel        = 228
	MageLevelLabel           = 229
	SurvivorLevelLabel       = 230
	ExperienceLabel          = 231
	NextLevelLabel           = 232
	OffenseLabel             = 233
	DefenseLabel             = 234
	DamageLabel              = 235
	WeightLimitLabel         = 237
	WeightLabel              = 238
	LightningResistanceLabel = 240
	FireResistanceLabel      = 241
	PoisonResistanceLabel    = 242
	SpiritResistanceLabel    = 243
)

// Object tooltips have their own format strings, including font markers.
const (
	WeaponTypeLabel       = 43
	RequiredAgilityLabel  = 46
	RequiredStrengthLabel = 47
	EmptyContainerLabel   = 50
	ContainerItemsLabel   = 51
	ContainerItemLabel    = 52
	ContainerWeightLabel  = 54
	ObjectWeightLabel     = 55
	LockedLabel           = 56
	DurabilityLabel       = 401
	EquipmentWeightLabel  = 402
	ArmorLabel            = 404
	WeaponDamageLabel     = 405
	RecoveryTimeLabel     = 440
	SwordLabel            = 636
	MaceLabel             = 637
	AxeLabel              = 638
	HammerLabel           = 639
	SpearLabel            = 640
	BowLabel              = 641
	CrossbowLabel         = 642
	DaggerLabel           = 644
	StaffLabel            = 645
	BackstabLabel         = 664
	ArmorCoverageLabel    = 748
)

// Dialogue and HUD messages in the text.cmp interface table.
const (
	InsufficientGoldLabel = 646
	ConversationWithLabel = 655
	HealthBarLabel        = 656
	ManaBarLabel          = 657
	ExperienceBarLabel    = 658
	StaminaBarLabel       = 660
	HealingCostLabel      = 675
)

// UI sound classes and events in nsound.dat.
const (
	NewGameSoundClass  = 1
	SelectorSoundClass = 2
	NewGameEvent       = 2
	SelectorEvent      = 7
	ConfirmEvent       = 14
	CancelEvent        = 15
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
