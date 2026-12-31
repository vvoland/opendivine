// SPDX-License-Identifier: GPL-3.0-only

//go:build playtest && gamedata

package game

import (
	"fmt"
	"image"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"gotest.tools/v3/assert"
	"grono.dev/opendivine/internal/game/character"
	"grono.dev/opendivine/internal/game/collision"
	"grono.dev/opendivine/pkg/assets/agentclass"
	"grono.dev/opendivine/pkg/assets/dialogue"
	"grono.dev/opendivine/pkg/assets/nsound"
	"grono.dev/opendivine/pkg/assets/story"
	"grono.dev/opendivine/pkg/skill"
)

func TestPlayStartupNPCs(t *testing.T) {
	t.Parallel()

	worlds, err := loadNPCs("../../gamedata", nil)
	assert.NilError(t, err)

	for region, actors := range worlds {
		t.Logf("world %d: %d NPCs", region, len(actors))
	}

	// Simon starts hidden; Goemoe uses a class named Aron.
	seen := make(map[string]npc)
	for _, n := range worlds[0] {
		seen[n.name] = n
	}

	for _, name := range []string{"Joram", "George", "Goemoe", "Lanilor", "Mardaneus"} {
		c := seen[name].actor
		assert.Assert(t, c != nil && c.StandingSprite != nil, "missing %s", name)
	}

	assert.Assert(t, seen["Hero"].actor == nil)
	simon := seen["Simon"]
	assert.Assert(t, simon.actor != nil && simon.data.Hidden)
	x, y := simon.actor.X, simon.actor.Y
	observer := &Game{player: &character.Character{X: x, Y: y + 32}, npcs: map[int][]npc{0: {simon}}, walkGrid: collision.NewGrid(), heroSight: 4}
	observer.talk.Session = &dialogue.Session{}
	observer.talk.bindings = &story.DialogBindings{Defaults: map[string]uint32{"Simon": 1}}
	assert.Assert(t, !simon.inView(x-64, y-128, x+64, y+32) && !observer.heroSees(&simon))
	assert.Equal(t, observer.dialogNPCAt(x, y-10), "")
	assert.Assert(t, simon.startFrame(117))

	for range 3 {
		observer.stepNPC(&simon)
	}

	assert.Assert(t, simon.inView(x-64, y-128, x+64, y+32) && observer.heroSees(&simon))
	assert.Equal(t, observer.dialogNPCAt(x, y-10), "Simon")
	assert.Assert(t, seen["George"].actor.StandingSprite != seen["Joram"].actor.StandingSprite)

	// These named foot positions correspond to the startup cells. Using
	// the grid origin instead puts Joram partly behind the wall.
	for _, name := range []string{"Joram", "George", "Goemoe"} {
		spawn, err := readSpawn("../../gamedata", "stps_"+name)
		assert.NilError(t, err)
		assert.Equal(t, seen[name].actor.X, spawn.X)
		assert.Equal(t, seen[name].actor.Y, spawn.Y)
	}

	// Sir Richard looks at the hero. East uses the same bank as west,
	// reflected. Seth has a multi-frame idle; Joram has just one pose.
	g := &Game{npcs: worlds, player: seen["Joram"].actor}
	player := *g.player
	g.player = &player
	richard := seen["Sir Richard"].actor
	player.X, player.Y = richard.X-64, richard.Y

	g.advanceNPCs()

	west := richard.StandingSprite
	assert.Assert(t, !richard.Mirrored)

	player.X += 128
	// Compare the same idle phase on both sides, even on a fast sequence.
	richard.AnimIdx, richard.AnimTick = 0, 0

	g.advanceNPCs()
	assert.Assert(t, richard.Mirrored && richard.StandingSprite == west)

	seth, joram := seen["Seth"].actor, seen["Joram"].actor
	first, still := seth.StandingSprite, joram.StandingSprite

	for i := 0; i < 8 && seth.StandingSprite == first; i++ {
		g.advanceNPCs()
	}

	assert.Assert(t, seth.StandingSprite != first && joram.StandingSprite == still)
	assert.Equal(t, joram.X, 8000.0)
	assert.Equal(t, joram.Y, 3728.0)
}

func TestPlayNPCActions(t *testing.T) {
	t.Parallel()

	worlds, err := loadNPCs("../../gamedata", nil)
	assert.NilError(t, err)

	g := &Game{npcs: worlds}
	n := g.sceneActor("Lanilor")
	assert.Assert(t, n != nil)
	g.npcs = map[int][]npc{0: {*n}}
	n = &g.npcs[0][0]
	// Lanilor's program requests action 16. Use the same sequence for
	// both commands to isolate the difference at the end of playback.
	assert.Assert(t, len(n.data.Actions[16]) > 0)

	idle := n.actor.StandingSprite
	for _, op := range []uint16{agentclass.OpChangeAction, agentclass.OpLoopingAction} {
		n.data.Program, n.data.PC = []uint16{op, 16}, 0

		g.advanceNPCs()
		assert.Equal(t, n.actor.AnimIdx, 0)
		assert.Equal(t, n.actor.AnimTick, 0)
		first := n.actor.StandingSprite
		assert.Assert(t, first != idle)

		frames := int(n.sprites.animations.Records[n.animationID()].FrameCount)
		assert.Assert(t, frames > 0)

		for i := 0; i < frames*8 && n.action != 0 && n.actor.AnimIdx < frames; i++ {
			g.advanceNPCs()
		}

		assert.Equal(t, n.action != 0, op == agentclass.OpLoopingAction)
		assert.Equal(t, n.actor.StandingSprite == first, op == agentclass.OpLoopingAction)
	}
}

func TestPlayPatrolFollow(t *testing.T) {
	t.Parallel()

	worlds, err := loadNPCs("../../gamedata", nil)
	assert.NilError(t, err)
	// Retain the shipped patrol loop and leader binding on an open grid.
	g := &Game{npcs: worlds, walkGrid: collision.NewGrid()}

	var follower *npc

	for region := range worlds {
		g.region = region
		if follower = g.sceneActor("Verdistis Patrol2"); follower != nil {
			break
		}
	}

	assert.Assert(t, follower != nil)

	leader := g.scriptTarget(496)
	assert.Assert(t, leader != nil)

	follower.actor.X, follower.actor.Y = 512, 512
	leader.X, leader.Y = 832, 512

	assert.Assert(t, g.stepNPC(follower) && follower.data.Running)

	for range 100 {
		g.stepNPC(follower)
	}

	x := follower.actor.X
	assert.Assert(t, x > 512 && x < leader.X && !follower.data.Running)
	leader.X += 320

	for range 4 {
		g.stepNPC(follower)
	}

	assert.Assert(t, follower.data.Running && follower.actor.X > x)
}

func TestPlayResumeNPCWalk(t *testing.T) {
	t.Parallel()

	g, err := New(Config{GamedataDir: "../../gamedata", PosX: 6100, PosY: 4896,
		Class: "warm", Zoom: 1, Dir: -1, WalkFrame: -1, Slot: -1})
	assert.NilError(t, err)
	assert.NilError(t, g.startNPCFrame(44))

	n := g.sceneActor("Lanilor")
	for i := 0; i < 120 && !n.actor.Moving; i++ {
		g.advanceNPCs()
	}

	assert.Assert(t, n.actor.Moving)
	n.data.Sight, n.data.Running = 6, true
	path := filepath.Join(t.TempDir(), "walking.json")
	assert.NilError(t, g.save(path))
	loaded, err := loadGame(g.cfg, path)
	assert.NilError(t, err)

	other := loaded.sceneActor("Lanilor")
	assert.Equal(t, other.data.Sight, 6)
	assert.Assert(t, other.data.Running)

	for range 120 {
		assert.Equal(t, other.actor.X, n.actor.X)
		assert.Equal(t, other.actor.Y, n.actor.Y)
		assert.Equal(t, other.action, n.action)
		assert.Equal(t, other.actor.AnimIdx, n.actor.AnimIdx)
		assert.Equal(t, other.data.PC, n.data.PC)
		g.advanceNPCs()
		loaded.advanceNPCs()
	}

	assert.Assert(t, !other.actor.Moving)
}

func TestPlayNPCWalk(t *testing.T) {
	t.Parallel()

	const dir = "../../gamedata"

	g, err := New(Config{GamedataDir: dir, PosX: 6100, PosY: 4896,
		Class: "warm", Zoom: 1, Dir: -1, WalkFrame: -1, Slot: -1})
	assert.NilError(t, err)
	assert.NilError(t, g.startNPCFrame(44))

	goal, err := readSpawn(dir, "stps_lanMAR")
	assert.NilError(t, err)

	for _, n := range g.npcs[0] {
		if n.name != "Lanilor" {
			continue
		}

		c := n.actor
		startX, startY := c.X, c.Y
		idle := c.StandingSprite

		var walked, animated bool

		for tick := range 120 {
			x, y, image := c.X, c.Y, c.StandingSprite

			g.advanceNPCs()
			assert.Assert(t, c.X >= x-4 && c.X <= x+4 && c.Y >= y-4 && c.Y <= y+4)

			if c.Moving {
				animated = animated || (walked && image != c.StandingSprite)
				walked = true

				assert.Assert(t, c.StandingSprite != idle)
			}

			if tick%20 == 19 {
				t.Logf("tick %d: (%g,%g) walking=%t", tick+1, c.X, c.Y, c.Moving)
			}
		}

		assert.Assert(t, walked && animated && !c.Moving)
		assert.Assert(t, startX != c.X && startY != c.Y)
		assert.Equal(t, c.X, goal.X)
		assert.Equal(t, c.Y, goal.Y)

		return
	}

	t.Fatal("missing Lanilor")
}

func tipText(rows []tipRow) []string {
	lines := make([]string, len(rows))
	for i, row := range rows {
		lines[i] = row.text
	}

	return lines
}

func TestPlayBasementTooltips(t *testing.T) {
	t.Parallel()

	const dir = "../../gamedata"

	spawn, err := ReadSpawn(dir)
	assert.NilError(t, err)
	g, err := New(Config{GamedataDir: dir, Region: spawn.Region, PosX: spawn.X, PosY: spawn.Y,
		Class: "warm", Zoom: 1, Dir: -1, WalkFrame: -1, Slot: -1})
	assert.NilError(t, err)

	// text.cmp groups 10 and 14, with the startup inventories in inv.i1.
	want := map[image.Point][]string{
		{9859, 58172}:  {"Ladder"},
		{10483, 58390}: {"Minor healing", "Weight 1"},
		{9545, 58415}:  {"Barrel", "Contains nothing", "Weight 500"},
		{9564, 58444}:  {"Barrel", "Contains nothing", "Weight 500"},
		{9476, 58446}:  {"Broken barrel", "Contains nothing", "Weight 300"},
		{9951, 58562}:  {"Chest", "Contains 1 item", "Weight 400"},
	}

	for i := range g.insts {
		in := &g.insts[i]

		pos := image.Pt(in.X, in.Y)
		if lines, ok := want[pos]; ok && in.Interactive {
			rows := g.objectTip(in)
			assert.DeepEqual(t, tipText(rows), lines)

			if in.contents != nil {
				assert.Equal(t, rows[1].font == &g.bag.art.yellow, in.contents.Count > 0)
			}

			delete(want, pos)
		}
	}

	assert.Equal(t, len(want), 0, "missing objects: %v", want)
}

func TestPlayBasementFootsteps(t *testing.T) {
	t.Parallel()

	g, err := New(Config{GamedataDir: "../../gamedata", PosX: 10016, PosY: 58576,
		Class: "warm", Zoom: 1, Dir: -1, WalkFrame: -1, Slot: -1})
	assert.NilError(t, err)

	var sounds []nsound.Key

	g.playSound = func(k nsound.Key) { sounds = append(sounds, k) }
	// Stone at the chest: a pair of footsteps per stride, none while idle.
	for _, speed := range []float64{heroWalkSpeed, heroWalkSpeed * 2} {
		for range 24 {
			g.stepMovement(1, 0, speed)
		}

		for range 24 {
			g.stepMovement(0, 0, speed)
		}
	}

	assert.DeepEqual(t, sounds, []nsound.Key{
		{Domain: nsound.Actors, Event: 1002}, {Domain: nsound.Actors, Event: 1002},
		{Domain: nsound.Actors, Event: 1009}, {Domain: nsound.Actors, Event: 1009},
	})
}

func recordObjectSounds(sounds *[]nsound.Key) func(nsound.Key) {
	return func(k nsound.Key) {
		if k.Domain == nsound.Objects {
			*sounds = append(*sounds, k)
		}
	}
}

func TestPlayBasementObjects(t *testing.T) {
	t.Parallel()

	const dir = "../../gamedata"

	spawn, err := ReadSpawn(dir)
	assert.NilError(t, err)
	g, err := New(Config{GamedataDir: dir, Region: spawn.Region, PosX: spawn.X, PosY: spawn.Y,
		Class: "warm", Zoom: 1, Dir: -1, WalkFrame: -1, Slot: -1})
	assert.NilError(t, err)
	p := playtest{t: t, game: g}
	find := func(x, y int) *objectInst {
		t.Helper()

		i := slices.IndexFunc(g.insts, func(in objectInst) bool { return in.X == x && in.Y == y && in.Interactive })
		assert.Assert(t, i >= 0, "missing object at %d,%d", x, y)

		return &g.insts[i]
	}
	click := func(in *objectInst) {
		t.Helper()
		p.click(float64(in.X+in.SpriteW/2), float64(in.Y-in.Elev+in.SpriteH/2))
	}
	candle := find(10462, 58392)
	click(candle)
	assert.Equal(t, candle.ObjID, 2354)
	click(candle)
	assert.Equal(t, candle.ObjID, 2329)
	g.advanceObjectAnimations()
	assert.Equal(t, candle.AnimationFrame, 1)

	for range 10 {
		g.advanceObjectAnimations()
	}

	assert.Equal(t, candle.AnimationFrame, 0)
	click(candle)

	barrel := find(9545, 58415)

	var sounds []nsound.Key

	g.playSound = recordObjectSounds(&sounds)
	// The other barrel overlaps the lower half of the rear barrel.
	p.click(9573, 58432)
	assert.Equal(t, barrel.ObjID, 139)
	assert.Assert(t, g.bag.container == barrel && barrel.Open)
	g.advanceObjectAnimations()
	img, _, _ := g.objectImage(*barrel)
	assert.Assert(t, img == g.objectSprite(1475).img)
	g.closeContainer()
	g.advanceObjectAnimations()
	img, _, _ = g.objectImage(*barrel)
	assert.Assert(t, img == g.objectSprite(139).img)
	g.setCombat(true)
	p.click(9573, 58432)
	assert.Assert(t, g.bag.container == barrel && barrel.Open && !barrel.locked())
	assert.DeepEqual(t, sounds, []nsound.Key{
		{Object: 139, Event: nsound.Use},
		{Object: 139, Event: nsound.Close},
		{Object: 139, Event: nsound.Break},
	})
	assert.DeepEqual(t, tipText(g.objectTip(barrel)), []string{"Broken barrel", "Contains nothing", "Weight 300"})
	assert.Equal(t, g.player.AnimSlot, 6)
	assert.Equal(t, find(9564, 58444).ObjID, 1480)
	path := filepath.Join(t.TempDir(), "objects.json")
	assert.NilError(t, g.save(path))
	g, err = loadGame(g.cfg, path)
	assert.NilError(t, err)
	assert.Equal(t, find(candle.X, candle.Y).ObjID, 2354)
	assert.DeepEqual(t, tipText(g.objectTip(find(barrel.X, barrel.Y))), tipText(g.objectTip(barrel)))
	p.game = g
	front := find(9564, 58444)

	g.clickWorld(9592, 58491)

	for range 100 {
		p.step(0, 0)

		if g.player.AnimSlot == 2 {
			break
		}
	}

	assert.Equal(t, g.player.AnimSlot, 2)
	g.setCombat(false)
	p.step(0, 0)
	assert.Equal(t, front.ObjID, 1480)
	g.setCombat(true)
	p.click(9592, 58491)
	assert.Equal(t, front.ObjID, 1621)

	knife := find(9583, 58508)
	click(knife)
	assert.Assert(t, knife.taken)
}

func TestPlayBasementChest(t *testing.T) {
	t.Parallel()

	const dir = "../../gamedata"

	spawn, err := ReadSpawn(dir)
	assert.NilError(t, err)
	g, err := New(Config{GamedataDir: dir, Region: spawn.Region, PosX: spawn.X, PosY: spawn.Y,
		Class: "warm", Zoom: 1, Dir: -1, WalkFrame: -1, Slot: -1})
	assert.NilError(t, err)
	p := playtest{t: t, game: g}

	var sounds []nsound.Key

	g.playSound = recordObjectSounds(&sounds)

	p.click(9980, 58593)

	chest := g.bag.container
	assert.Assert(t, chest != nil && chest.Open)
	assert.Equal(t, chest.contents.Count, 1)

	checkLid := func(id, dx, dy int) {
		t.Helper()

		img, x, y := g.objectImage(*chest)
		assert.Assert(t, img == g.objectSprite(id).img, "expected chest sprite %d", id)
		assert.Equal(t, x, dx)
		assert.Equal(t, y, dy)
	}
	checkLid(182, 0, 0)
	g.advanceObjectAnimations()
	checkLid(183, -3, -15)
	g.advanceObjectAnimations()
	checkLid(184, -7, -25)
	g.advanceObjectAnimations()
	checkLid(184, -7, -25)

	lidX, lidY := float64(chest.X+20), float64(chest.Y-chest.Elev-10)
	assert.Assert(t, g.objectContainsWorld(chest, lidX, lidY))

	// Original 1024x768 chest capture: the pile at (280,204) contains 25 gold.
	g.Layout(1024, 768)
	id, cursor := g.plateAt(280, 204)
	assert.Equal(t, id, containerPlate)
	g.clickSheet(id, cursor)
	assert.Equal(t, chest.contents.Count, 0)
	g.clickSheet(id, cursor) // empty slot
	g.clickSheet(id, g.bag.art.close[id].pos)
	assert.Assert(t, g.bag.container == nil && !chest.Open)
	g.advanceObjectAnimations()
	checkLid(183, -3, -15)
	g.advanceObjectAnimations()
	checkLid(182, 0, 0)
	assert.Assert(t, !g.objectContainsWorld(chest, lidX, lidY))
	assert.DeepEqual(t, sounds, []nsound.Key{
		{Object: 182, Event: nsound.Use},
		{Object: 773, Event: nsound.Move},
		{Object: 182, Event: nsound.Close},
	})
	path := filepath.Join(t.TempDir(), "gold.json")
	assert.NilError(t, g.save(path))
	loaded, err := loadGame(g.cfg, path)
	assert.NilError(t, err)
	loaded.openOrClosePlate(bagPlate)
	assert.Equal(t, len(loaded.bag.stacks), 1)
	assert.Equal(t, loaded.bag.stacks[0], itemStack{class: 773, count: 25})
	p.game = loaded
	p.click(9980, 58593)
	assert.Equal(t, len(loaded.bag.container.contents.Items), 0)
}

func TestPlayKnifeCondition(t *testing.T) {
	t.Parallel()

	const dir = "../../gamedata"

	spawn, err := ReadSpawn(dir)
	assert.NilError(t, err)
	g, err := New(Config{GamedataDir: dir, Region: spawn.Region, PosX: spawn.X, PosY: spawn.Y,
		Class: "warm", Zoom: 1, Dir: -1, WalkFrame: -1, Slot: -1})
	assert.NilError(t, err)

	i := slices.IndexFunc(g.insts, func(in objectInst) bool { return in.X == 9583 && in.Y == 58508 && in.pickup })
	assert.Assert(t, i >= 0)
	in := &g.insts[i]
	x, y := float64(in.X+in.SpriteW/2), float64(in.Y-in.Elev+in.SpriteH/2)
	assert.Equal(t, g.objectAtWorld(x, y, true), i)
	// The equipped blade and loose knife differ from the 48x48 HUD button.
	assert.Equal(t, g.equipmentIcon(in.ObjID).Bounds().Size(), image.Pt(58, 175))
	assert.Equal(t, g.bagIcon(in.ObjID).Bounds().Size(), image.Pt(20, 16))
	before := slices.Clone(g.bag.conditions)
	lines := tipText(g.objectTip(in))
	assert.Assert(t, slices.Equal(g.bag.conditions, before))
	assert.DeepEqual(t, lines[2:], []string{"Weight 20", "Damage : 4-12", "Recuperation time 5", "Can be used for Assassin's Kiss(1)", "Type:Dagger"})

	var current, maximum int

	_, err = fmt.Sscanf(lines[1], "Durability %d/%d", &current, &maximum)
	assert.NilError(t, err)

	switch lines[0] {
	case "Wrecked Knife", "Destroyed Knife", "Broken Knife":
		assert.Equal(t, maximum, 1)
	case "Cracked Knife":
		assert.Assert(t, maximum >= 1 && maximum <= 3)
	case "Worn Knife":
		assert.Assert(t, maximum >= 3 && maximum <= 7)
	case "New Knife":
		assert.Assert(t, maximum >= 9 && maximum <= 13)
	default:
		t.Fatalf("unexpected starting knife: %v", lines)
	}

	assert.Assert(t, current >= min(3, maximum) && current <= maximum)
	assert.DeepEqual(t, tipText(g.objectTip(in)), lines)
	g.collect(in)
	knife := itemStack{class: in.ObjID, count: 1}
	assert.DeepEqual(t, tipText(g.carriedTip(knife)), lines)

	j := slices.IndexFunc(g.insts, func(in objectInst) bool { return in.X == 10329 && in.Y == 58432 && in.pickup })
	assert.Assert(t, j >= 0)
	boots := &g.insts[j]
	rows := g.objectTip(boots)
	sandals := tipText(rows)
	assert.Assert(t, strings.HasSuffix(sandals[0], " Sandals"))
	assert.DeepEqual(t, sandals[2:], []string{"Weight 3", "Armor : 20", "5 percent chance of absorbing damage"})
	assert.Assert(t, rows[3].font == &g.bag.art.magic && rows[4].font == &g.bag.art.magic)
	g.collect(boots)
	stack := itemStack{class: boots.ObjID, count: 1, index: 1}
	assert.DeepEqual(t, tipText(g.carriedTip(stack)), sandals)
	path := filepath.Join(t.TempDir(), "knife.json")
	assert.NilError(t, g.save(path))
	loaded, err := loadGame(g.cfg, path)
	assert.NilError(t, err)
	assert.DeepEqual(t, tipText(loaded.carriedTip(knife)), lines)
	assert.DeepEqual(t, tipText(loaded.carriedTip(stack)), sandals)

	// Another knife must not replace the first or inherit its condition.
	g.openOrClosePlate(bagPlate)
	g.showTab(2)
	assert.Equal(t, len(g.bag.visible), 0)

	second := *in
	second.ordinal, second.taken, second.ColliderIdx = len(g.insts)+1, false, -1
	g.placeEquipment(&second)
	g.condition(&second).Prefix = "Second"
	g.collect(&second)
	assert.Equal(t, len(g.bag.visible), 1)
	assert.Equal(t, g.carriedTip(g.bag.visible[0])[0].text, "Second Knife")
	assert.DeepEqual(t, tipText(g.carriedTip(knife)), lines)
	g.unequip("Weapon")
	assert.Equal(t, len(g.bag.visible), 2)
	drag := g.bag.pickItem(bagPlate, image.Pt(96, 83))
	assert.Assert(t, drag != nil)
	g.dropItem(drag, gearPlate, image.Pt(45, 96))
	assert.Equal(t, g.bag.worn["Weapon"], 2)
	assert.NilError(t, g.save(path))
	loaded, err = loadGame(g.cfg, path)
	assert.NilError(t, err)
	loaded.openOrClosePlate(bagPlate)
	loaded.showTab(2)
	assert.Equal(t, len(loaded.bag.visible), 1)
	assert.DeepEqual(t, tipText(loaded.carriedTip(loaded.bag.visible[0])), lines)
	assert.Equal(t, loaded.carriedTip(itemStack{class: in.ObjID, count: 1, index: loaded.bag.worn["Weapon"]})[0].text, "Second Knife")
}

func TestPlayScaledControls(t *testing.T) {
	t.Parallel()

	const dir = "../../gamedata"

	spawn, err := ReadSpawn(dir)
	assert.NilError(t, err)
	g, err := New(Config{GamedataDir: dir, Region: spawn.Region, PosX: spawn.X, PosY: spawn.Y, Class: "warm", Zoom: 1, Dir: -1, WalkFrame: -1, Slot: -1})
	assert.NilError(t, err)
	g.openOrClosePlate(bagPlate)

	for _, size := range []struct {
		w, h  int
		scale float64
	}{
		{1024, 768, 1}, {1280, 720, 1}, {1920, 1080, 1}, {3440, 1080, 1},
		{2560, 1440, 2}, {3840, 2160, 2}, {5120, 2880, 4}, {7680, 4320, 4},
	} {
		g.Layout(size.w, size.h)
		// The weapons tab is 103 pixels into the bag at native size.
		mx := size.w/2 + int((60+103)*size.scale)
		my := size.h - int((367-30)*size.scale)
		id, pt := g.plateAt(mx, my)
		assert.Equal(t, id, bagPlate)
		assert.Assert(t, pt.In(g.bag.art.tabs[1].area))

		// Check the center of the combat button after resizing the window.
		hud := g.hud.back.Bounds().Size()
		button := g.hud.combat.area
		center := button.Min.Add(button.Max).Div(2)
		mx = size.w/2 + int(float64(center.X-hud.X/2)*size.scale)
		my = size.h - int(float64(hud.Y-center.Y)*size.scale)
		_, _, _, pt = g.hudPosition(mx, my)
		assert.Assert(t, pt.In(button))
	}

	var sounds []nsound.Key

	g.playSound = func(k nsound.Key) { sounds = append(sounds, k) }
	g.clickSheet(bagPlate, image.Pt(103, 30))
	g.clickSheet(bagPlate, image.Pt(305, 155)) // track, not an arrow
	g.clickSheet(bagPlate, image.Pt(305, 65))
	g.clickSheet(bagPlate, g.bag.art.close[bagPlate].pos)
	assert.DeepEqual(t, sounds, []nsound.Key{
		{Domain: nsound.UI, Object: 6, Event: 2},
		{Domain: nsound.UI, Event: 3},
		{Domain: nsound.UI, Event: 2},
	})
}

func TestPlayPanelsKeepWalking(t *testing.T) {
	t.Parallel()

	const dir = "../../gamedata"

	spawn, err := ReadSpawn(dir)
	assert.NilError(t, err)
	g, err := New(Config{GamedataDir: dir, Region: spawn.Region, PosX: spawn.X, PosY: spawn.Y,
		Class: "warm", Zoom: 1, Dir: -1, WalkFrame: -1, Slot: -1})
	assert.NilError(t, err)
	g.Layout(1024, 768)

	g.destX, g.destY, g.hasDest = 10080, 58512, true
	for _, id := range []plate{bagPlate, statusPlate, gearPlate} {
		g.openOrClosePlate(id)
		assert.Assert(t, slices.Contains(g.bag.plates, id))
		x, y := g.player.X, g.player.Y
		g.hud.paused = true
		assert.NilError(t, g.Update())
		assert.Equal(t, g.player.X, x)
		assert.Equal(t, g.player.Y, y)
		g.hud.paused = false
		assert.NilError(t, g.Update())
		assert.Assert(t, g.player.X != x || g.player.Y != y, "plate %d interrupted walking", id)
		g.openOrClosePlate(id)
	}
}

func TestPlayBedsidePotion(t *testing.T) {
	t.Parallel()

	const dir = "../../gamedata"

	spawn, err := ReadSpawn(dir)
	assert.NilError(t, err)
	g, err := New(Config{GamedataDir: dir, Region: spawn.Region, PosX: spawn.X, PosY: spawn.Y,
		Class: "warm", Zoom: 1, Dir: -1, WalkFrame: -1, Slot: -1})
	assert.NilError(t, err)
	p := playtest{t: t, game: g}
	// The original 1024×768 view puts the bottle at (762,329).
	p.step(0, 0)

	x, y := g.camX+762-512, g.camY+329-384
	i := g.objectAtWorld(x, y, false)
	assert.Assert(t, i >= 0)
	in := &g.insts[i]
	obj := g.catalog.Entries[in.ObjID]
	assert.Equal(t, obj.Name, "Minor Health")
	assert.Assert(t, g.interactionDistance(in) > useReach)
	g.Layout(1024, 768)
	assert.Equal(t, g.worldTargetAt(762, 329), i)
	// The original Alt label extends to the right of the bottle. Clicking
	// the text targets the bottle, not the floor or furniture behind it.
	labels := g.objectLabels()
	assert.Equal(t, len(labels), 2)
	assert.Assert(t, !g.objectContainsWorld(in, x+48, y))
	bottle := g.labelAt(labels, 810, 329)
	assert.Equal(t, bottle, i)

	sandals := g.labelAt(labels, 676, 417)
	assert.Assert(t, sandals >= 0 && sandals != i)

	for _, label := range labels {
		if label.index == sandals {
			full := g.objectTip(&g.insts[sandals])
			assert.Assert(t, len(full) > 3)
			assert.DeepEqual(t, tipText(label.lines), tipText(full[:3]))
		}
	}

	var sounds []nsound.Key

	g.playSound = recordObjectSounds(&sounds)
	lines := tipText(g.objectTip(in))
	assert.Assert(t, g.interactWithObject(&g.insts[bottle]))
	assert.Assert(t, g.useRoute != nil && g.useRoute.target == in)
	p.step(0, 0)
	assert.Equal(t, len(g.bag.items), 0)
	p.step(-1, 0)

	for range 160 {
		p.step(0, 0)
	}

	assert.Assert(t, !in.taken)
	assert.Equal(t, len(sounds), 0)
	p.click(x, y)
	assert.DeepEqual(t, sounds, []nsound.Key{{Object: in.ObjID, Event: nsound.Move}})
	assert.DeepEqual(t, g.bag.items, []int{in.ObjID})
	assert.DeepEqual(t, tipText(g.carriedTip(itemStack{class: in.ObjID, count: 1})), lines)
	assert.Assert(t, in.taken)

	for _, label := range g.objectLabels() {
		assert.Assert(t, label.index != i)
	}

	assert.Check(t, g.worldTargetAt(512+int(x-g.camX), 384+int(y-g.camY)) != i)
	assert.Assert(t, g.interactionDistance(in) <= useReach)
}

// TestPlayBasementExit needs the installed world, not a synthetic corridor.
// A camera change alone must not pass: walk away from the landing upstairs.
func TestPlayBasementExit(t *testing.T) {
	t.Parallel()

	const dir = "../../gamedata"

	spawn, err := ReadSpawn(dir)
	assert.NilError(t, err)

	g, err := New(Config{
		GamedataDir: dir, Region: spawn.Region, PosX: spawn.X, PosY: spawn.Y,
		Class: "warm", Zoom: 1, Dir: -1, WalkFrame: -1, Slot: -1,
	})
	assert.NilError(t, err)

	p := playtest{t: t, game: g}
	t.Cleanup(p.logFailure)

	stats := g.player.Startup
	assert.Assert(t, stats != nil)
	assert.Equal(t, stats.HP, 60)
	assert.Equal(t, stats.Mana, 30)
	assert.Equal(t, stats.Strength, 15)
	assert.Equal(t, stats.Level, 1)
	assert.Equal(t, g.hudValues()[3], [2]int64{3000, 3000})

	// Walk around the end of the stone wall, then up to the ladder.
	p.click(10080, 58512)
	p.click(9952, 58512)
	p.click(9888, 58448)
	assert.Assert(t, g.player.Y > 58000)

	p.click(9901, 58286)
	assert.Equal(t, g.player.X, 8160.0)
	assert.Equal(t, g.player.Y, 3792.0)

	assert.Equal(t, g.camX, g.player.X)
	assert.Equal(t, g.camY, g.player.Y)

	// Use the exposed hatch behind the table, then climb back up.
	assert.Assert(t, !g.talk.Active())
	p.click(8184, 3736)
	assert.Equal(t, g.player.X, 9856.0)
	assert.Equal(t, g.player.Y, 58448.0)
	p.click(9901, 58286)
	assert.Assert(t, g.player.Y < 3824)

	p.click(8064, 3904)
	assert.Assert(t, g.player.X < 8100 && g.player.Y > 3872)
	assert.Assert(t, g.talk.Active())
	assert.Equal(t, g.talk.speaker, "Joram")
	assert.Equal(t, g.talk.Answer().Index, uint32(7194))
	assert.Assert(t, !g.player.Moving)
	assert.Equal(t, g.player.Dir, 5) // northwest toward Joram, not along the approach
	assert.Assert(t, len(g.talk.Answer().Text) > 0)

	var clicks []nsound.Key

	g.playSound = func(k nsound.Key) {
		if k.Domain == nsound.UI {
			clicks = append(clicks, k)
		}
	}
	// The story can forbid leaving a conversation, but not reading its log.
	dialogAction := g.talk.plate.dual.action.area
	dialogHistory := g.talk.plate.dual.history.area
	g.talk.EventChanged(453, true)
	assert.Assert(t, !g.clickDialogButton(dialogAction.Min, 1))
	g.closeDialog()
	assert.Assert(t, g.talk.Active())
	assert.Assert(t, g.clickDialogButton(dialogHistory.Min, 1))
	assert.Assert(t, g.talk.plate.readingHistory)
	assert.Assert(t, g.clickDialogButton(dialogAction.Min, 1))
	assert.Assert(t, !g.talk.plate.readingHistory && g.talk.Active())
	assert.DeepEqual(t, clicks, []nsound.Key{
		{Domain: nsound.UI, Object: 4, Event: 17},
		{Domain: nsound.UI, Event: 2},
	})

	// The short route through the greeting: leave, thank him, goodbye.
	g.chooseReply(2)
	assert.Equal(t, g.talk.Answer().Index, uint32(7228))
	assert.Assert(t, g.clickDialogButton(dialogHistory.Min, 1))
	_, logRows := g.dialogText()
	assert.Assert(t, logRows[0].yellow && !logRows[2].yellow)
	assert.Equal(t, logRows[2].text, "Take care.")
	assert.Assert(t, !g.clickDialogButton(dialogHistory.Min, len(logRows)))
	g.closeDialog()
	g.talk.Choose(0)
	assert.Equal(t, g.talk.Answer().Index, uint32(7234))
	g.talk.Choose(1)
	p.step(0, 0)
	assert.Assert(t, !g.talk.Active())
	assert.Assert(t, !g.talk.closeDisabled)
	assert.Equal(t, len(g.journal.entries), 0)

	// Crossing the threshold again must not restart the completed greeting.
	p.click(8160, 3792)
	p.click(8064, 3904)
	assert.Assert(t, !g.talk.Active())

	// The street exit is in the slanted west wall, not by the barrels.
	p.click(7728, 3984)

	idx := g.objectAtWorld(7670, 3936, true)
	assert.Assert(t, idx >= 0)

	door := &g.insts[idx]
	assert.Assert(t, door.ToggleCollider && !door.Open)
	p.click(7670, 3936)
	assert.Assert(t, door.Open)
	// The entrance is not enough: only crossing the threshold should
	// start the cutaway. The original street click should then finish.
	assert.Equal(t, len(g.scenes), 1)
	scene := &g.scenes[0]
	assert.Assert(t, !scene.done && g.cutaway == nil)
	assert.Equal(t, scene.target.name, "Lanilor")

	var voice string

	g.talk.OnVoice = func(name string) { voice = name }
	g.voicePlaying = func() bool { return voice != "" }
	g.clickWorld(7552, 3920)

	for range 60 {
		p.step(0, 0)

		if g.camX < 6100 {
			break
		}
	}

	assert.Assert(t, g.camX < 6100 && g.player.X > 7500)
	assert.Assert(t, g.visibleShroud() == nil)

	for range 80 {
		p.step(0, 0)
	}

	assert.Assert(t, scene.playing != nil)
	assert.Equal(t, len(scene.playing.lines), 4)
	assert.Equal(t, scene.target.actor.X, 5888.0)
	assert.Equal(t, scene.target.actor.Y, 4944.0)

	// The recording, not the subtitle length, controls the next line.
	for range 5 * engineTPS {
		p.step(0, 0)
	}

	assert.Equal(t, voice, "mv_328")
	voice = ""

	p.step(0, 0)

	clicks = nil

	assert.Assert(t, !g.clickDialogButton(dialogHistory.Min, 1))
	assert.Assert(t, !g.clickDialogButton(g.talk.plate.mono.down.pos, 1))
	assert.Equal(t, len(clicks), 0)

	for _, want := range []string{"mv_329", "mv_330", "mv_331"} {
		assert.Equal(t, voice, want)
		assert.Assert(t, g.clickDialogButton(g.talk.plate.mono.action.pos, 1))
		assert.DeepEqual(t, clicks, []nsound.Key{{Domain: nsound.UI, Object: 4, Event: 1}})
		clicks = nil

		p.step(0, 0)
	}

	assert.Equal(t, voice, "")

	assert.Assert(t, g.cutaway != nil)

	for range 175 {
		p.step(0, 0)
	}

	assert.Assert(t, g.cutaway != nil)

	for range 45 {
		p.step(0, 0)
	}

	assert.Assert(t, scene.done && !g.hasDest && !scene.second)
	assert.Equal(t, g.camX, g.player.X)
	assert.Equal(t, g.camY, g.player.Y)
	// Watching the scene must not explore the street for the hero.
	fog := g.visibleShroud()
	assert.Assert(t, fog != nil && fog.opaqueAt(scene.target.actor.X, scene.target.actor.Y))

	path := filepath.Join(t.TempDir(), "street.json")
	assert.NilError(t, g.save(path))
	loaded, err := loadGame(g.cfg, path)
	assert.NilError(t, err)
	assert.Assert(t, loaded.scenes[0].done)
	assert.Equal(t, loaded.scenes[0].target.actor.X, scene.target.actor.X)
	assert.Equal(t, loaded.scenes[0].target.actor.Y, scene.target.actor.Y)
	assert.Equal(t, loaded.sceneActor("Mardaneus").actor.X, g.sceneActor("Mardaneus").actor.X)
	assert.Equal(t, loaded.sceneActor("Mardaneus").actor.Y, g.sceneActor("Mardaneus").actor.Y)
	loaded.winW, loaded.winH = 8000, 6000
	assert.Assert(t, !loaded.checkSightScene())
	// The hero can see the healers now. A cured Mardaneus must not cast.
	loaded.player.X, loaded.player.Y = scene.target.actor.X, scene.target.actor.Y
	loaded.talk.SetEvent(33, true)
	assert.Assert(t, !loaded.checkSightScene())
	loaded.talk.SetEvent(33, false)
	assert.Assert(t, loaded.checkSightScene())
	s := loaded.cutaway
	assert.Equal(t, len(s.playing.lines), 7)
	assert.Equal(t, s.playing.lines[0].Voice, uint32(332))
	assert.Equal(t, s.playing.lines[6].Voice, uint32(338))
	assert.Assert(t, loaded.visibleShroud() == nil)

	// Remembering a dialogue event is not itself a spell. Replay the
	// same cue without its caster and with a different spell.
	for _, missingCaster := range []bool{true, false} {
		cue := *s.playing
		cue.lines = cue.lines[5:]
		cue.remaining = 0
		key := cue.lines[0].Event
		actions := loaded.talk.bindings.Speech.Actions
		original := actions[key]

		changed := slices.Clone(original)
		for i := range changed {
			if changed[i].Caster != "" {
				if missingCaster {
					changed[i].Caster = "absent"
				} else {
					changed[i].Spell = 0
				}
			}
		}

		actions[key] = changed
		probe := *s
		probe.playing = &cue
		loaded.stepSpeech(&probe)
		assert.Assert(t, !s.target.actor.Frozen && loaded.talk.Event(37))
		loaded.talk.SetEvent(37, false)

		actions[key] = original
	}

	for range 6 {
		assert.Assert(t, !s.target.actor.Frozen)
		s.playing.remaining = 0

		loaded.stepMovement(0, 0, heroWalkSpeed)
	}

	assert.Assert(t, s.target.actor.Frozen && loaded.talk.Event(37))
	s.playing.remaining = 0

	loaded.stepMovement(0, 0, heroWalkSpeed)
	assert.Assert(t, loaded.cutaway == nil && !loaded.checkSightScene())
	assert.NilError(t, loaded.save(path))
	resumed, err := loadGame(g.cfg, path)
	assert.NilError(t, err)
	assert.Assert(t, resumed.scenes[0].target.actor.Frozen && resumed.talk.Event(37))
	assert.Assert(t, resumed.talkTo("Lanilor"))
	assert.Assert(t, strings.Contains(resumed.talk.Answer().Text, "icy"))
	t.Logf("after freeze: %s", resumed.talk.Answer().Text)

	// A click on a distant NPC still sets a walk target. Test a nearby
	// click separately, without claiming a walk from the street to the shop.
	g.clickWorld(7456, 5650)
	assert.Assert(t, !g.talk.Active() && g.hasDest)
	x, y := g.player.X, g.player.Y
	g.player.X, g.player.Y = 7510, 5700
	g.clickWorld(7456, 5650)
	assert.Assert(t, g.talk.Active() && !g.hasDest)
	assert.Equal(t, g.talk.speaker, "George")
	assert.Equal(t, g.talk.Answer().Index, uint32(2457))
	assert.Equal(t, g.talk.ReplyCount(), 3)
	g.talk.Close()
	g.player.X, g.player.Y = x, y

	assert.Assert(t, !scene.from.Contains(g.player.X, g.player.Y))

	g.winW, g.winH = 1024, 768
	for _, pt := range [][2]float64{{7148, 4214}, {6744, 4496}, {6340, 4772}, {5924, 4746}, {5650, 4980}, {5664, 5280}, {5472, 5392}, {5248, 5488}} {
		g.clickWorld(pt[0], pt[1])

		for range 160 {
			p.step(0, 0)

			if scene.second || !g.hasDest {
				break
			}
		}

		t.Logf("street: hero %g,%g; Lanilor %g,%g; Mardaneus %g,%g", g.player.X, g.player.Y, scene.target.actor.X, scene.target.actor.Y, g.sceneActor("Mardaneus").actor.X, g.sceneActor("Mardaneus").actor.Y)

		if scene.second {
			break
		}
	}

	assert.Assert(t, scene.second && scene.playing != nil)
	assert.Assert(t, g.visibleShroud() == nil)
}

func TestJournalJumpRevealsHiddenCompletion(t *testing.T) {
	t.Parallel()

	j := journal{entries: []uint32{7, 9}, status: map[uint32]uint32{7: 3, 9: 3}, hideCompleted: true}
	j.selectPage(0)
	assert.Equal(t, j.page, -1)
	j.jumpLatest()
	assert.Assert(t, !j.hideCompleted)
	assert.Equal(t, j.entries[j.page], uint32(7))
}

func TestPlayRejectBrokenDialogueFont(t *testing.T) {
	t.Parallel()

	root, err := filepath.Abs("../../gamedata")
	assert.NilError(t, err)

	dir := t.TempDir()
	for _, name := range []string{"static", "dat", "main", "localizations"} {
		assert.NilError(t, os.Symlink(filepath.Join(root, name), filepath.Join(dir, name)))
	}

	fonts := filepath.Join(dir, "fonts")
	assert.NilError(t, os.Mkdir(fonts, 0o755))

	entries, err := os.ReadDir(filepath.Join(root, "fonts"))
	assert.NilError(t, err)

	const broken = "dialog_white.fnt"
	for _, font := range entries {
		if font.Name() != broken {
			assert.NilError(t, os.Symlink(filepath.Join(root, "fonts", font.Name()), filepath.Join(fonts, font.Name())))
		}
	}

	assert.NilError(t, os.WriteFile(filepath.Join(fonts, broken), []byte("invalid"), 0o600))

	g, err := New(Config{GamedataDir: dir, Class: "warm", Zoom: 1, Dir: -1, WalkFrame: -1, Slot: -1})
	assert.Assert(t, g == nil)
	assert.ErrorContains(t, err, broken)
}

func TestPlayJournal(t *testing.T) {
	t.Parallel()

	const dir = "../../gamedata"

	ui, err := loadPlateAssets(dir)
	assert.NilError(t, err)
	c, err := loadConversation(dir, ui)
	assert.NilError(t, err)

	g := Game{talk: c}
	g.npcs, err = loadNPCs(dir, nil)
	assert.NilError(t, err)
	assert.NilError(t, g.loadJournal(dir, ui))
	assert.Assert(t, g.talkTo("Joram"))
	assert.Equal(t, g.sceneActor(g.talk.speaker).data.Portrait, 146)
	portrait := g.dialogPortrait(g.talk.speaker)
	assert.Assert(t, portrait != nil)
	assert.Equal(t, portrait.Bounds().Size(), image.Pt(59, 59))

	chosen := g.talk.Reply(1).Text
	g.chooseReply(1) // What is this place?
	g.talk.plate.readingHistory = true
	_, rows := g.dialogText()

	var log strings.Builder

	for _, row := range rows {
		assert.Equal(t, row.reply, 0)
		log.WriteString(row.text + " ")
	}

	assert.Assert(t, strings.Contains(log.String(), chosen))

	g.talk.plate.readingHistory = false
	assert.Equal(t, len(g.journal.entries), 0)
	assert.Equal(t, g.talk.Reply(1).Index, uint32(7209))
	g.talk.Choose(1)
	assert.Equal(t, len(g.journal.entries), 1)
	id := g.journal.entries[0]
	assert.Equal(t, g.journal.quests[id].Title, "Restore Mardaneus' sanity.")
	assert.Assert(t, g.journal.unread)
	g.talk.Close()

	// Hearing about the job isn't enough. Accepting it adds another
	// entry without replacing the one from the previous conversation.
	assert.Assert(t, g.talkTo("George"))
	g.talk.Choose(1)
	g.talk.Choose(0)
	assert.Equal(t, len(g.journal.entries), 1)
	assert.Equal(t, g.talk.Reply(0).Index, uint32(2467))
	g.talk.Choose(0)
	assert.Equal(t, len(g.journal.entries), 2)
	assert.Equal(t, g.journal.entries[0], id)
	assert.Equal(t, g.journal.quests[g.journal.entries[1]].Title, "Collect herbs for George.")
}

func TestPlayCreatedHero(t *testing.T) {
	t.Parallel()

	cfg := Config{GamedataDir: "../../gamedata", Class: "wizm", HeroName: "Mira", Portrait: 1057, Difficulty: 2, PosX: 7160, PosY: 5820, Zoom: 1, Dir: -1, WalkFrame: -1, Slot: -1}
	g, err := New(cfg)
	assert.NilError(t, err)
	assert.Equal(t, g.hudValues()[3], [2]int64{3000, 3000})
	g.player.Moving = true
	g.updateStamina(true)
	g.player.Moving = false
	assert.Equal(t, g.hudValues()[3], [2]int64{2995, 3000})
	path := filepath.Join(t.TempDir(), "quicksave.json")
	assert.NilError(t, g.save(path))
	// F6 may be pressed from another character, not just after F5.
	cfg.Class, cfg.HeroName, cfg.Portrait = "warm", "Kai", 1051
	cfg.Difficulty = 0
	loaded, err := loadGame(cfg, path)
	assert.NilError(t, err)
	assert.Equal(t, loaded.cfg.Class, "wizm")
	assert.Equal(t, loaded.cfg.Portrait, 1057)
	assert.Equal(t, loaded.cfg.Difficulty, 2)
	assert.Equal(t, loaded.hudValues()[3], [2]int64{2995, 3000})
	s := loaded.player.Startup
	assert.Equal(t, s.Name, "Mira")
	assert.Equal(t, s.HP, 40)
	assert.Equal(t, s.Mana, 90)
	assert.Equal(t, s.Intelligence, 15)
	assert.Equal(t, loaded.player.StartingSkills, [2]skill.ID{skill.SummonRats, skill.Meteorstrike})
}

func TestPlayEquipment(t *testing.T) {
	t.Parallel()

	g, err := New(Config{GamedataDir: "../../gamedata", PosX: 7160, PosY: 5820,
		Class: "warm", Zoom: 1, Dir: -1, WalkFrame: -1, Slot: -1})
	assert.NilError(t, err)
	// The two swords overlap on the table.
	g.clickWorld(7147, 5755)
	g.clickWorld(7147, 5755)
	g.clickWorld(7164, 5731)
	assert.Equal(t, len(g.bag.items), 3)
	giant, sword, shield := g.bag.items[0], g.bag.items[1], g.bag.items[2]
	assert.Equal(t, g.catalog.Entries[giant].Name, "Giant Sword")
	assert.Equal(t, g.catalog.Entries[sword].Name, "Short Sword")
	assert.Equal(t, g.catalog.Entries[shield].Name, "Metal Shield")

	g.openOrClosePlate(bagPlate)
	assert.Assert(t, g.bag.art != nil)

	const sandals = 6852
	assert.Equal(t, g.equipmentIcon(sandals).Bounds().Size(), image.Pt(58, 66))
	assert.Equal(t, g.bagIcon(sword).Bounds().Size(), image.Pt(45, 11))
	assert.Equal(t, g.equipmentIcon(sword).Bounds().Size(), image.Pt(58, 175))

	assert.Equal(t, g.bag.worn["Weapon"], 1)
	g.unequip("Weapon")
	g.showTab(2)
	drag := g.bag.pickItem(bagPlate, image.Pt(96, 83))
	assert.Assert(t, drag != nil)
	g.dropItem(drag, gearPlate, image.Pt(175, 96)) // wrong slot
	assert.Equal(t, len(g.bag.worn), 0)
	g.dropItem(drag, gearPlate, image.Pt(45, 96))
	assert.Equal(t, g.bag.worn["Weapon"], 1)
	drag = g.bag.pickItem(gearPlate, image.Pt(45, 96))
	assert.Assert(t, drag != nil)
	g.dropItem(drag, bagPlate, image.Pt(40, 83)) // occupied by the giant sword
	assert.Equal(t, g.bag.worn["Weapon"], 1)

	pos := image.Pt(199, 180)
	g.dropItem(drag, bagPlate, pos)
	assert.Equal(t, len(g.bag.worn), 0)
	g.equipItem(1, true)
	g.equipItem(0, true)
	g.equipItem(2, true) // needs 25 strength
	assert.Equal(t, len(g.bag.worn), 1)
	assert.Equal(t, g.bag.worn["Weapon"], 1)
	assert.Equal(t, g.player.Equip.WeaponCls, byte('D'))
	assert.Equal(t, g.player.AnimSlot, 0)

	var sounds []nsound.Key

	g.playSound = func(k nsound.Key) { sounds = append(sounds, k) }
	g.setCombat(true)
	assert.Equal(t, g.player.AnimSlot, 6)
	assert.Equal(t, len(sounds), 0)
	assert.Equal(t, g.hud.combat.click, nsound.Key{Domain: nsound.UI, Object: 7, Event: 10})
	path := filepath.Join(t.TempDir(), "quicksave.json")
	assert.NilError(t, g.save(path))
	loaded, err := loadGame(g.cfg, path)
	assert.NilError(t, err)
	assert.Equal(t, loaded.player.Equip, g.player.Equip)
	assert.Assert(t, loaded.player.Combat)
	assert.Equal(t, loaded.player.AnimSlot, 6)
	loaded.playSound = g.playSound
	loaded.setCombat(false)
	assert.Equal(t, loaded.player.AnimSlot, 0)
	assert.Equal(t, len(sounds), 0)
	assert.DeepEqual(t, loaded.bag.items, g.bag.items)
	assert.Equal(t, loaded.bag.worn["Weapon"], 1)
	loaded.openOrClosePlate(bagPlate)
	loaded.showTab(2)
	assert.Assert(t, loaded.bag.pickItem(bagPlate, pos) == nil)
	loaded.unequip("Weapon")
	drag = loaded.bag.pickItem(bagPlate, pos)
	assert.Assert(t, drag != nil)
	assert.Equal(t, drag.class, sword)
	assert.DeepEqual(t, loaded.bag.items, []int{giant, sword, shield})
	assert.Equal(t, loaded.player.Equip.Weapon, byte(0))
	assert.DeepEqual(t, loaded.bag.items, g.bag.items)
}

func TestPlayHerbDelivery(t *testing.T) {
	t.Parallel()

	// Stand west of the entrance so Tutamun stays in sight past the tree.
	g, err := New(Config{GamedataDir: "../../gamedata", PosX: 7264, PosY: 6000,
		Class: "warm", Zoom: 1, Dir: -1, WalkFrame: -1, Slot: -1})
	assert.NilError(t, err)

	findDoor := func(x float64) *objectInst {
		t.Helper()

		i := g.objectAtWorld(x, 5710, true)
		assert.Assert(t, i >= 0)

		return &g.insts[i]
	}

	const closedX, openX = 7606, 7550

	door := findDoor(closedX)
	assert.Assert(t, door.locked())
	assert.Assert(t, g.roofAt(7341, 5593), "shop interior visible from the street")
	p := playtest{t: t, game: g}
	t.Cleanup(p.logFailure)

	waitScene := func() {
		t.Helper()

		for i := 0; i < 600 && g.cutaway != nil && !g.talk.Active(); i++ {
			if g.cutaway.playing != nil {
				g.cutaway.playing.remaining = 0
			}

			p.step(0, 0)
		}

		assert.Assert(t, g.cutaway == nil || g.talk.Active())
	}
	// Approach from outside. The argument and departure precede the shop greeting.
	p.step(0, 0)
	assert.Assert(t, !g.roofAt(7341, 5593), "roof covers the argument")
	waitScene()
	assert.Assert(t, g.talk.Active())
	assert.Equal(t, g.talk.speaker, "Tutamun")
	assert.Assert(t, g.roofAt(7341, 5593), "outdoor dialogue should leave the shop covered")
	g.talk.Close()

	vampire := g.sceneActor("Tutamun")
	for i := 0; i < 300 && g.cutaway != nil; i++ {
		x := vampire.actor.X

		p.step(0, 0)
		assert.Assert(t, vampire.actor.X <= x, "Tutamun doubled back at %g, %g", x, vampire.actor.Y)
	}

	assert.Assert(t, vampire.actor.X < 6912)
	// The departure callback starts the final frame on the next tick.
	p.step(0, 0)
	assert.Assert(t, vampire.data.Hidden)
	p.click(7328, 6000)

	path := filepath.Join(t.TempDir(), "quicksave.json")
	assert.NilError(t, g.save(path))
	g.clickWorld(7328, 5750)

	for i := 0; i < 200 && !g.talk.Active(); i++ {
		p.step(0, 0)
	}

	assert.Assert(t, g.talk.Active())
	assert.Equal(t, g.talk.speaker, "George")
	assert.Assert(t, !g.roofAt(7341, 5593), "roof covers the shop greeting")
	// The second choice wraps in the original 580x230 panel. Both lines
	// select the same reply; the gap before the third must not select it.
	_, greeting := g.dialogText()
	assert.Assert(t, greeting[0].yellow)

	form := g.dialogForm()
	for y, reply := range map[int]int{80: 1, 104: 2, 119: 2, 129: 0, 140: 3} {
		assert.Equal(t, form.replyAt(greeting, image.Pt(100, y), 0), reply)
	}

	g.talk.Close()
	assert.Assert(t, door.locked())
	// George and the counter overlap here. The player is across the counter,
	// outside object reach but still close enough to talk.
	g.player.X, g.player.Y = 7328, 5748
	assert.Assert(t, !g.roofAt(7341, 5593), "roof covers the counter indoors")
	g.player.Face(0, 1) // turn away before clicking across the counter
	g.advanceNPCs()
	assert.Equal(t, g.sceneActor("George").facing, 8) // south, toward the hero
	assert.Equal(t, g.hoverObjectAt(7341, 5593), -1)
	g.clickWorld(7341, 5593)
	assert.Assert(t, g.talk.Active())
	assert.Equal(t, g.talk.speaker, "George")
	assert.Equal(t, g.player.Dir, 6)
	g.talk.Close()
	// Both shop keys exist in the world but start invisible.
	for _, pos := range [][2]float64{{7432, 5704}, {7499, 5659}} {
		if i := g.objectAtWorld(pos[0], pos[1], false); i >= 0 {
			assert.Assert(t, g.insts[i].ObjID != 817, "hidden key at %v", pos)
		}
	}
	// Repeat the entrance from a save made after Tutamun left.
	g, err = loadGame(g.cfg, path)
	assert.NilError(t, err)
	assert.Assert(t, g.sceneActor("Tutamun").data.Hidden)
	p.game = g
	door = findDoor(closedX)

	g.clickWorld(7328, 5750)

	for i := 0; i < 200 && !g.talk.Active(); i++ {
		p.step(0, 0)
	}

	assert.Assert(t, g.talk.Active())

	for _, choice := range []int{1, 0, 0, 0} {
		g.talk.Choose(choice)
	}

	assert.Assert(t, !g.talk.Active())
	assert.Equal(t, g.journal.status[9], uint32(1))
	assert.Assert(t, !door.locked() && !door.Open)

	george := g.sceneActor("George")
	// In div.exe George walks east behind the counter for 16 ticks,
	// then turns toward the crates. Each pose lasts two movement ticks.
	walking := 0

	for i := 0; i < 300 && !door.Open; i++ {
		p.step(0, 0)

		if !george.actor.Moving {
			continue
		}

		walking++
		if walking <= 16 {
			assert.Equal(t, george.actor.X, 7328+float64(4*walking))
			assert.Equal(t, george.actor.Y, 5616.0)
			assert.Assert(t, george.actor.Mirrored && george.animationID() == 964)
			assert.Equal(t, george.actor.AnimIdx, (walking-1)/2)
			assert.Equal(t, george.actor.Y-float64(george.actor.ClassAnchorY), 5522.0)
		} else if walking == 32 {
			assert.Equal(t, george.actor.X, 7456.0)
			assert.Equal(t, george.actor.Y, 5584.0)
			assert.Equal(t, george.actor.Y-float64(george.actor.ClassAnchorY), 5490.0)
		} else if walking == 41 || walking == 42 {
			// He steps toward the doorway, then finishes the turn in place.
			assert.Equal(t, george.actor.X, 7490.0)
			assert.Equal(t, george.actor.Y, 5588.0)
			assert.Equal(t, george.facing, 10-(walking-41))
			assert.Equal(t, george.actor.AnimIdx, 20)
		}
	}

	assert.Equal(t, walking, 73)
	assert.Assert(t, door.Open)
	assert.Equal(t, george.actor.X, 7552.0)
	assert.Equal(t, george.actor.Y, 5712.0)
	// The bedroom door swings left through the edge-on pose. Its open
	// sprite must be clickable and the empty doorway must not be.
	checkSwing := func(ids ...int) {
		t.Helper()

		for _, id := range ids {
			g.advanceObjectAnimations()
			img, _, _ := g.objectImage(*door)
			assert.Assert(t, img == g.objectSprite(id).img, "expected door sprite %d", id)
		}
	}
	checkSwing(66, 64, 64)
	assert.Assert(t, findDoor(openX) == door)
	assert.Assert(t, !g.objectContainsWorld(door, closedX, 5710))
	// div.exe continues through the opening, turns east, then angles
	// northeast. Walking east immediately leads into a blind corner.
	walking = 0
	for i := 0; i < 100 && walking < 26; i++ {
		p.step(0, 0)

		if !george.actor.Moving {
			continue
		}

		walking++
		switch walking {
		case 16:
			assert.Equal(t, george.actor.X, 7584.0)
			assert.Equal(t, george.actor.Y, 5776.0)
		case 26:
			assert.Equal(t, george.actor.X, 7620.0)
			assert.Equal(t, george.actor.Y, 5774.0)
		}
	}

	assert.Equal(t, walking, 26)
	waitScene()
	assert.Equal(t, george.actor.X, 7808.0)
	assert.Equal(t, george.actor.Y, 5744.0)
	g.clickWorld(7980, 5683)
	assert.Assert(t, g.hasDest && len(g.bag.items) == 0)
	p.click(7470, 5760)
	p.click(7570, 5804)
	waitScene()
	p.click(7730, 5760)
	waitScene()
	p.click(7940, 5700)
	assert.NilError(t, g.save(path))
	g.clickWorld(7980, 5683)
	assert.Equal(t, len(g.bag.items), 1)
	assert.Equal(t, g.catalog.Entries[g.bag.items[0]].Name, "Drudanae")
	assert.Assert(t, g.cutaway != nil && g.cutaway.playing != nil)
	assert.Equal(t, g.cutaway.playing.speaker, "George")
	assert.Equal(t, g.cutaway.playing.lines[0].Voice, uint32(484))
	waitScene()
	p.click(7750, 5760)
	g.clickWorld(7808, 5714)
	assert.Assert(t, g.talk.Active())

	for i := 0; i < g.talk.ReplyCount(); i++ {
		assert.Assert(t, g.talk.Reply(i).Index != 2482, "George still offers to accept the stolen plant")
	}

	g.talk.Close()

	// Bring another Drudanae from the garden instead of taking his plant.
	g, err = loadGame(g.cfg, path)
	assert.NilError(t, err)

	p.game = g
	for i := range g.insts {
		in := &g.insts[i]
		if in.X == 4919 && in.Y == 3851 && in.ObjID == 3217 {
			g.collect(in)
			break
		}
	}

	assert.Equal(t, len(g.bag.items), 1)
	assert.Assert(t, g.cutaway == nil && !g.talk.Event(4023))
	// An inventory refresh is not a request from the current speaker.
	g.talk.SetEvent(203, false)
	assert.Equal(t, len(g.bag.items), 1)
	g.syncCarried(g.bag.items[0])
	assert.Assert(t, !g.hasDest)
	assert.NilError(t, g.save(path))
	x, y := g.player.X, g.player.Y
	g, err = loadGame(g.cfg, path)
	assert.NilError(t, err)

	p.game = g
	assert.Equal(t, g.player.X, x)
	assert.Equal(t, g.player.Y, y)
	assert.Equal(t, g.journal.status[9], uint32(1))

	door = findDoor(openX)
	assert.Assert(t, door.Open && !door.locked())
	assert.Equal(t, g.sceneActor("George").actor.X, 7808.0)
	assert.Assert(t, g.objectAtWorld(7980, 5683, true) >= 0)
	assert.Equal(t, len(g.bag.items), 1)

	p.click(7744, 5760)
	p.click(7640, 5760)
	p.click(openX, 5710)
	assert.Assert(t, !door.Open)
	checkSwing(66, 65, 65)
	p.click(closedX, 5710)
	assert.Assert(t, door.Open)
	p.click(7750, 5760)
	g.clickWorld(7808, 5714)
	assert.Assert(t, g.talk.Active())
	assert.Equal(t, g.talk.Reply(0).Index, uint32(2482))
	g.talk.Choose(0)
	assert.Equal(t, g.talk.Answer().Index, uint32(2483))
	assert.Equal(t, len(g.bag.items), 0)
	assert.Equal(t, g.journal.status[9], uint32(3))
	assert.Assert(t, g.save(path) != nil)
	previous, err := loadGame(g.cfg, path)
	assert.NilError(t, err)
	assert.Equal(t, len(previous.bag.items), 1)
	assert.Equal(t, previous.journal.status[9], uint32(1))
	g.talk.Close()
	assert.NilError(t, g.save(path))
	g, err = loadGame(g.cfg, path)
	assert.NilError(t, err)
	assert.Equal(t, len(g.bag.items), 0)
	assert.Equal(t, g.journal.status[9], uint32(3))

	assert.NilError(t, g.loadRegion(0))
	assert.Assert(t, g.objectAtWorld(7980, 5683, true) >= 0)
	// The alternate placement of the same herb is still invisible.
	assert.Equal(t, g.objectAtWorld(8004, 5659, true), -1)
}

// The abandoned house reuses both sprites. Neither end should lead to Joram.
func TestPlayAbandonedHouseLadder(t *testing.T) {
	t.Parallel()

	g, err := New(Config{
		GamedataDir: "../../gamedata", PosX: 11680, PosY: 2768,
		Class: "warm", Zoom: 1, Dir: -1, WalkFrame: -1, Slot: -1,
	})
	assert.NilError(t, err)

	p := playtest{t: t, game: g}
	p.click(11720, 2720)
	assert.Equal(t, g.player.X, 13440.0)
	assert.Equal(t, g.player.Y, 36112.0)

	p.click(13486, 35950)
	assert.Equal(t, g.player.X, 11680.0)
	assert.Equal(t, g.player.Y, 2768.0)
}
