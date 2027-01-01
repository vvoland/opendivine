// SPDX-License-Identifier: GPL-3.0-only

//go:build linux

package main

import (
	"fmt"
	"strings"
)

// A branch describes a reusable game state, not the inputs used to reach it.
type branch struct {
	parent     *branch
	name, step string
	limit      int
}

func (b *branch) prefix() string {
	if b == nil {
		return ""
	}

	return b.parent.prefix() + b.step
}

// Keep the full objective and budget in the original checkpoint format.
// The unexported start is supplied by the current queue, not loaded from disk.
type scenario struct {
	ID, Goal string
	Limit    int
	start    *branch
}

func (b *branch) test(id, objective string, limit int) scenario {
	return scenario{id, b.prefix() + objective, limit, b}
}

func scenarios() []scenario {
	creator := &branch{nil, "creator", "Choose New Game. ", 4}
	warrior := &branch{creator, "male-warrior", "Select the male warrior with the axe. Verify the class says Warrior. ", 5}
	bed := &branch{warrior, "bedroom", "Confirm to enter the stone bedroom. ", 5}
	bag := &branch{bed, "bottle-in-bag", "Collect the red bottle near the bed, open inventory and select Herbs and Potions. ", 9}
	empty := &branch{bed, "empty-bag", "Open inventory, ", 4}
	up := &branch{bed, "upstairs", "Leave through the arch and climb the ladder to the wooden room. ", 14}
	joram := &branch{up, "greeting", "Approach the healer until his greeting and choices appear. ", 8}
	leave := &branch{joram, "farewell", "End the conversation using farewell choices. ", 8}

	list := []scenario{
		warrior.test("creator-warrior", "Stop before confirming. Report the visible attributes, class and name.", 8),
		bag.test("potion-tooltip", "Hover the bottle without clicking. Read its tooltip including weight.", 15),
		up.test("basement-exit", "Stop immediately on reaching the wooden floor, even if a conversation opens. Report the room change.", 18),
		bag.test("potion-full", "With a fresh, uninjured hero, click the bottle once, move away and hover its previous location. Report remaining bottle, tooltip and health bar.", 18),
		joram.test("joram-first", "Stop on the first greeting. Transcribe the visible choices in order.", 21),
		bag.test("bag-drag", "Drag the bottle to clear space in the middle of the same bag. Hover it and report its final location and tooltip.", 18),
		bed.test("journal-start", "Click the HUD diary book once. Report any visible entries or empty pages.", 12),
		bed.test("hero-stats", "Open stats. Stop on the panel and read current and maximum health, mana and carrying weight.", 10),
		warrior.test("portrait", "Use the portrait cycling arrow once. Stop on the changed portrait and describe the difference.", 9),
		warrior.test("difficulty", "Use the difficulty arrows to select Hard. Report the visible difficulty and stats before confirming.", 10),
		bed.test("potion-world", "Hover the red bottle on the bedside table without picking it up. Read the label if present.", 10),
		bed.test("equipment-start", "Open equipment and describe which slots contain actual gear, not painted silhouettes.", 10),
		bag.test("bag-tabs", "Switch to the weapons tab then back to Herbs and Potions. Report visible items.", 16),
		bag.test("bag-reopen", "Close then reopen inventory. Stop immediately and report the active category and visible items.", 16),
		bag.test("bag-persist", "Drag the bottle to clear space near the middle of the inventory. Switch to weapons and back. Report where it appears now.", 19),
		bag.test("bag-weight", "Open stats too. Read carrying weight and max capacity with the bottle collected.", 16),
		bag.test("bag-drop", "Drag the bottle out of the window to clear floor near the hero. Report whether it is visible on the floor or in inventory.", 17),
		bag.test("potion-slot", "Drag the bottle to the helmet slot after opening equipment. Report the contents of both windows.", 18),
		bed.test("open-panels", "Open stats, inventory and equipment in that order. Report visibility and overlap of all three.", 13),
		bed.test("close-panels", "Open inventory and equipment. Click only the inventory close button. Report which windows remain.", 13),
		bed.test("pause-key", "Toggle pause once using pause. Report any visible pause indicator.", 10),
		bed.test("pause-bag", "Toggle pause, then open inventory. Report whether both the pause indicator and inventory appear.", 12),
		bed.test("bed-use", "Click the bed once, wait once, and report any visible changes, text or hero movement.", 11),
		bed.test("arch", "Click the dark doorway in the wall once. Stop and describe any movement and newly visible architecture.", 10),
		bed.test("ladder-label", "Walk through the arch until you see a ladder. Hover it but do not climb. Read any label.", 15),
		up.test("hatch", "If a greeting appears say goodbye. Find the trapdoor to the basement and hover without using it. Read its label.", 26),
		leave.test("return-trip", "Use the floor hatch to return to the stone basement. Stop as soon as the ladder is visible again.", 29),
		joram.test("joram-rescue", "Ask who rescued you once. Stop at his answer and report the next choices.", 22),
		joram.test("joram-place", "Choose the question about this place. Stop at the answer and report location and reply choices.", 22),
		joram.test("joram-farewell", "Select Take care once. Report the immediate response and new options.", 22),
		leave.test("joram-repeat", "Talk to the same healer again. Record his second greeting and choices.", 29),
		joram.test("joram-george", "Follow the conversation about needing supplies until you can ask where George lives. Ask that and record the answer.", 29),
		joram.test("joram-mardaneus", "Investigate the healers' troubles by asking about Mardaneus. Stop when his condition is explained. Report the visible dialogue.", 30),
		leave.test("joram-journal", "Open the diary via the book icon and report quest titles, or an empty journal.", 29),
		leave.test("house-container", "Find and open a container or bookcase in the wooden house. Stop once a contents window opens. Describe it.", 31),
		leave.test("house-loot", "Open a container in the wooden room. Try to take one item into inventory. Report what is visible afterward.", 33),
		leave.test("aleroth", "Find a door outside. Stop when the hero stands outdoors. Describe the street.", 32),
		leave.test("george", "Explore outside and find George the merchant. Stop if he greets you. Report his visible dialogue.", 36),
		leave.test("lanilor", "Walk outside and explore the streets. Look for an encounter involving Lanilor or Mardaneus. Stop if a scene starts.", 36),
	}

	for _, class := range []string{"female warrior", "male mage", "female mage", "male survivor", "female survivor"} {
		id := strings.ReplaceAll(class, " ", "-")
		selected := &branch{creator, id, "Select the " + class + ". Verify the class heading and portrait. ", 7}
		list = append(list, selected.test("creator-"+id, "Before confirming report class and all visible attribute values.", 11),
			selected.test("stats-"+id, "Confirm and open stats in the stone room. Report hero class, current and maximum HP and mana.", 13))
	}

	for _, control := range []string{"inventory", "equipment", "stats", "diary", "automap", "skills", "potions", "spells", "pause", "health bar", "mana bar", "stamina bar"} {
		list = append(list, bed.test("hud-"+strings.ReplaceAll(control, " ", "-"), fmt.Sprintf("Hover the %s on the HUD without clicking it. Read any tooltip or numeric text; do not infer a label from artwork.", control), 11))
	}

	for _, tab := range []string{"armor", "weapons", "scrolls", "potions", "miscellaneous"} {
		list = append(list, empty.test("tab-"+tab, "click the "+tab+" category tab, then hover that tab and report visible label and items.", 12))
	}

	return list
}
