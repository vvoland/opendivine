// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"log"
	"math"
	"strings"

	"grono.dev/opendivine/pkg/assets/nsound"
	"grono.dev/opendivine/pkg/assets/objects"
	"grono.dev/opendivine/pkg/assets/story"
)

func (g *Game) storyQuery(name string, args []story.Value) bool {
	if name != "GetCounter" || len(args) != 3 || args[0].Text != "ENGINE_GAME" {
		return false
	}

	value, ok := g.counters[args[1].Text]
	if !ok {
		return false
	}

	args[2].Bits = uint32(value)

	return true
}

// Only engine calls reach this bridge. Scene scheduling, dialogue selection
// and the distinction between opening and unlocking live in story procedures.
func (g *Game) storyCall(name string, args []story.Value) {
	e := g.talk.entries

	if len(args) == 0 {
		return
	}

	npcName := strings.TrimPrefix(args[0].Text, "NPC_")

	switch name {
	case "EarthQuake":
		if len(args) == 2 && args[0].Text == "ENGINE_GAME" {
			g.effects.Quake = int(args[1].Bits)
			if g.effects.Quake == 0 {
				g.effects.shakeX, g.effects.shakeY = 0, 0
			}
		}
	case "ChangeHeight":
		if in := g.storyObject(args[0]); in != nil && len(args) == 3 && args[2].Bits > 0 {
			g.changeHeight(in, int(args[1].Bits), int(args[2].Bits))
		}
	case "CastLightning":
		if len(args) != 2 {
			return
		}

		from, to := g.storyObject(args[0]), g.storyObject(args[1])
		if from != nil && to != nil {
			g.effects.Bolts = append(g.effects.Bolts, storyBolt{From: from.storyIndex, To: to.storyIndex})
		}
	case "PlaySound", "PlaySoundAtObject":
		// The bank only retains keys with a zero middle word.
		if g.playSound == nil || len(args) != 5 || args[3].Bits != 0 {
			return
		}

		if name == "PlaySoundAtObject" && g.storyObject(args[0]) == nil {
			return
		}

		g.playSound(nsound.Key{Domain: nsound.Domain(args[1].Bits), Object: int(args[2].Bits), Event: nsound.Event(args[4].Bits)})
	case "LaunchTimer":
		if len(args) == 3 && args[0].Text == "ENGINE_GAME" && int32(args[2].Bits) >= 0 {
			g.timers = append(g.timers, storyTimer{Name: args[1].Text, Remaining: args[2].Bits})
		}
	case "SetObjectVisibility":
		in := g.storyObject(args[0])
		if in == nil || len(args) != 2 || args[1].Bits > 1 {
			return
		}

		visible := args[1].Bits == 1
		in.setVisible(visible)
		g.recordObject(in)
		key := placement{g.region, in.ordinal}
		change := g.changedObjects[key]
		change.Visible = &visible
		g.changedObjects[key] = change
	case "SetObjectBitProperty", "SetObjectProperty":
		// sb_wt_use controls whether the placement accepts another click.
		in := g.storyObject(args[0])
		if in == nil || len(args) != 3 || args[1].Bits != objects.SWorldUseBit || args[2].Bits > 1 {
			return
		}

		enabled := args[2].Bits == 1
		in.setWorldUse(enabled)
		g.recordObject(in)
		key := placement{g.region, in.ordinal}
		change := g.changedObjects[key]
		change.Usable = &enabled
		g.changedObjects[key] = change
	case "Use":
		if in := g.storyObject(args[0]); in != nil && len(args) == 1 && !in.using {
			in.using = true
			g.useObject(in)
			in.using = false
		}
	case "SetInvisibility":
		if n := g.storyActor(args[0]); n != nil && len(args) == 2 && args[1].Bits <= 1 {
			n.data.Hidden = args[1].Bits == 1
			n.scripted = true
		}
	case "SetRunning":
		if n := g.storyActor(args[0]); n != nil && len(args) == 2 && args[1].Bits <= 1 {
			n.data.Running = args[1].Bits != 0 && !n.data.CannotRun
			n.scripted = true
		}
	case "Attack_Direct":
		if len(args) != 2 {
			return
		}

		n, target := g.storyActor(args[0]), g.storyActor(args[1])
		if n == nil || target == nil || n == target || n == &g.heroScript {
			return
		}

		n.scripted = true
		n.attackTarget = &target.data.ID
		n.route, n.approach, n.walk = nil, nil, nil
	case "CreateCounter", "IncrementCounter", "DecrementCounter":
		if len(args) != 3 || args[0].Text != "ENGINE_GAME" {
			return
		}

		if g.counters == nil {
			g.counters = make(map[string]int)
		}

		delta := int(int32(args[2].Bits))
		if name == "CreateCounter" {
			g.counters[args[1].Text] = delta
			return
		}

		if name == "DecrementCounter" {
			delta = -delta
		}

		g.counters[args[1].Text] += delta
	case "SetCosts":
		// The story computes healing, identification and repair prices.
		if len(args) != 4 {
			return
		}

		if g.healing.prices == nil {
			g.healing.prices = make(map[story.Value]int)
		}

		g.healing.prices[args[0]] = int(int32(args[1].Bits))
	case "StartHealing":
		g.offerHealing(args[0])
	case "SetStill":
		if args[0] == e.actors["Hero"] {
			g.player.Step(0, 0, false)
		}
	case "SetDialog":
		if id, ok := e.Symbol(args[1]); ok {
			e.dialogs[npcName] = id
		}
	case "StartDialog":
		if id, ok := e.dialogs[npcName]; ok {
			g.startDialog(npcName, id)
		}
	case "DialogEnableCloseButton":
		g.talk.closeDisabled = args[1].Bits == 0
	case "SetDialogEvent":
		if id, ok := e.Symbol(args[0]); ok {
			g.talk.SetEvent(id, args[1].Bits != 0)
		}
	case "Unlock_Direct", "Open_Direct", "Close_Direct":
		if id, ok := e.Symbol(args[0]); ok {
			g.storyDoor(name, id)
		}
	case "StartScriptFrame_Direct":
		n := g.storyActor(args[0])
		if n == nil {
			return
		}

		frame := args[1].Text
		if id, ok := n.sprites.frames[frame]; ok && n.startFrame(id) {
			n.storyFrame = frame
		} else {
			log.Printf("NPC %q: cannot start %q", n.name, frame)
		}
	case "SetLocation":
		n := g.storyActor(args[0])

		id, ok := e.Symbol(args[1])
		if n == nil || n == &g.heroScript || !ok || g.locations == nil || int(id) >= len(g.locations.Records) {
			return
		}

		loc := g.locations.Records[id]
		if int(loc.V3) == g.region {
			n.actor.X, n.actor.Y = float64(loc.V0), float64(loc.V1)
			n.scripted = true
		}
	case "SceneIsRunning":
		if args[1].Bits != 0 {
			g.cutaway = &exitScene{scripted: true, hideShroud: e.hideShroud}
		} else if g.cutaway != nil && g.cutaway.scripted {
			g.finishScene(g.cutaway)
		}
	case "SetRenderShroud":
		e.hideShroud = args[1].Bits == 0
		if g.cutaway != nil && g.cutaway.scripted {
			g.cutaway.hideShroud = e.hideShroud
		}
	case "CameraToNpc", "LockOnNpc":
		if s := g.cutaway; s != nil && s.scripted {
			s.target = g.storyActor(args[1])
			if name == "CameraToNpc" {
				s.cameraEvent = args[2].Text
				s.cameraSpeed = float64(args[3].Bits)
			}
		}
	case "StartMonologue":
		g.storySpeech(args[1].Text)
	}
}

func (g *Game) storyObject(v story.Value) *objectInst {
	id, ok := g.talk.entries.Symbol(v)
	if !ok || v.Type != uint32(story.SymbolObject) {
		return nil
	}

	in := g.storyObjects[id+1]
	if in == nil || in.taken {
		return nil
	}

	return in
}

func (g *Game) storyActor(v story.Value) *npc {
	if v == g.talk.entries.actors["Hero"] && g.heroScript.data != nil {
		return &g.heroScript
	}

	// Symbol names can use underscores where the placement has spaces.
	if id, ok := g.talk.entries.Symbol(v); ok && v.Type == uint32(story.SymbolNPC) {
		actors := g.npcs[g.region]
		for i := range actors {
			if actors[i].data.ID == int(id) {
				return &actors[i]
			}
		}
	}

	return g.sceneActor(strings.TrimPrefix(v.Text, "NPC_"))
}

// The cursor reads sb_wt_use directly, while clicks use Interactive.
func (in *objectInst) setWorldUse(enabled bool) {
	in.Interactive = enabled
	if enabled {
		in.state.Flags |= objects.SWorldUse
	} else {
		in.state.Flags &^= objects.SWorldUse
	}
}

func (in *objectInst) setVisible(visible bool) {
	if visible {
		in.state.Flags &^= objects.SInvisible
	} else {
		in.state.Flags |= objects.SInvisible
	}
}

func (g *Game) storyDoor(action string, id uint32) {
	for i := range g.insts {
		in := &g.insts[i]
		if in.storyIndex != id+1 {
			continue
		}

		if action == "Unlock_Direct" && in.landing != nil {
			in.state.Flags &^= objects.SLocked
			g.recordObject(in)

			return
		}

		if !in.ToggleCollider {
			continue
		}

		if action == "Unlock_Direct" {
			if in.locked() {
				in.state.Flags &^= objects.SLocked
				g.restampDoor(in)
				g.recordObject(in)
			}
		} else if in.Open != (action == "Open_Direct") {
			g.toggleDoor(in)
		}
	}
}

func (g *Game) stepStoryScene(s *exitScene) {
	// Unsupported commands or blocked walks must not trap the player.
	s.ticks++
	if s.ticks > 30*engineTPS {
		log.Print("unresolved story scene")
		g.finishScene(s)

		return
	}

	if s.target == nil {
		return
	}

	x, y := s.target.actor.CameraTarget()
	if s.cameraEvent == "" {
		g.camX, g.camY = x, y
		return
	}

	dx, dy := x-g.camX, y-g.camY
	if d := math.Hypot(dx, dy); s.cameraSpeed > 0 && d > s.cameraSpeed {
		g.camX += dx * s.cameraSpeed / d
		g.camY += dy * s.cameraSpeed / d

		return
	}

	g.camX, g.camY = x, y
	label := s.cameraEvent
	s.cameraEvent = ""

	g.talk.entries.emit("CameraEvent", story.Value{Type: uint32(story.SymbolEngine), Text: "ENGINE_GAME"}, story.Value{Type: 3, Text: label})
}
