// SPDX-License-Identifier: GPL-3.0-only

package agentclass

// NPC program opcodes from div.exe (re_docs/npc-ai.md).
// Frame scans must skip even commands the interpreter cannot execute.
const (
	OpSetLocation         = 1
	OpMoveToLocation      = 2
	OpChangeAction        = 3
	OpWait                = 4
	OpJumpToLoopPoint     = 7
	OpAppearNearNPC       = 8
	OpSetLoopPoint        = 12
	OpSetHitpoints        = 13
	OpLeaveTo             = 18
	OpSetSight            = 23
	OpFollowNPC           = 28
	OpMoveToNPCInRange    = 43
	OpScriptFrameStart    = 78
	OpScriptFrameEnd      = 79
	OpCastSpell           = 80
	OpCannotDie           = 81
	OpCanDie              = 82
	OpSetBehavior         = 85
	OpBehave              = 86
	OpSetSpellLevel       = 87
	OpSetSpellKnowledge   = 88
	OpForceSleep          = 90
	OpAttack              = 91
	OpMoveToNPC           = 92
	OpEnableSightEvents   = 93
	OpDisableSightEvents  = 94
	OpLookAtNPC           = 95
	OpSeeAll              = 96
	OpLookDirection       = 98
	OpSetTactics          = 99
	OpSetFightMode        = 100
	OpMoveToNPCPair       = 101
	OpEndPreprocess       = 103
	OpClearInventory      = 106
	OpVisible             = 107
	OpGoto                = 109
	OpEvent               = 111
	OpSetTreasure         = 115
	OpRegenerateInventory = 116
	OpRunning             = 119
	OpLookAtPair          = 121
	OpLoopingAction       = 122
)

// ScriptInstruction returns the first instruction including its operands,
// or nil for an unknown or truncated instruction.
// Widths are in 16-bit words (div.exe 0x64a7b0).
func ScriptInstruction(code []uint16) []uint16 {
	if len(code) == 0 {
		return nil
	}

	var width int

	switch code[0] {
	case OpJumpToLoopPoint, OpSetLoopPoint, OpCannotDie, OpCanDie, OpBehave,
		OpForceSleep, OpEnableSightEvents, OpDisableSightEvents, OpSeeAll,
		OpEndPreprocess, OpClearInventory, OpRegenerateInventory:
		width = 1
	case OpSetLocation, OpMoveToLocation, OpChangeAction, OpSetHitpoints,
		OpLeaveTo, OpSetSight, OpFollowNPC, OpScriptFrameStart, OpScriptFrameEnd,
		OpSetBehavior, OpAttack, OpMoveToNPC, OpLookAtNPC, OpLookDirection,
		OpSetFightMode, OpVisible, OpGoto, OpEvent, OpSetTreasure, OpRunning,
		OpLoopingAction:
		width = 2
	case OpWait, OpAppearNearNPC, OpMoveToNPCInRange, OpCastSpell,
		OpSetSpellLevel, OpSetSpellKnowledge, OpSetTactics, OpMoveToNPCPair,
		OpLookAtPair:
		width = 3
	default:
		return nil
	}

	if len(code) < width {
		return nil
	}

	return code[:width]
}
