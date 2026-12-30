// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"fmt"
	"image"
	"log"

	"grono.dev/opendivine/internal/game/collision"
	"grono.dev/opendivine/internal/game/mover"
	"grono.dev/opendivine/pkg/assets/agentclass"
	"grono.dev/opendivine/pkg/assets/story"
)

func (g *Game) startNPCFrame(id int) error {
	actors := g.npcs[g.region]
	for i := range actors {
		n := &actors[i]
		if n.startFrame(id) {
			return nil
		}
	}

	return fmt.Errorf("no NPC script frame %d in region %d", id, g.region)
}

func (n *npc) startFrame(id int) bool {
	p := n.data
	for pc := 0; pc < len(p.Program); {
		cmd := agentclass.ScriptInstruction(p.Program[pc:])
		if cmd == nil {
			break
		}

		pc += len(cmd)
		if cmd[0] == agentclass.OpScriptFrameStart && int(cmd[1]) == id {
			p.PC = pc
			n.wait, n.walk, n.route = 0, nil, nil
			log.Printf("NPC %q: start script frame %d", n.name, id)

			return true
		}
	}

	return false
}

// stepNPC returns whether the actor walked this tick. Yield after an action;
// limit control transfers so even an empty loop cannot stall the game.
func (g *Game) stepNPC(n *npc) bool {
	if n.wait > 0 {
		n.wait--
		return false
	}

	p := n.data
	// Allow a loop marker, a jump, and an action in the same tick.
	for range 3 {
		if p.PC >= len(p.Program) {
			return false
		}

		cmd := agentclass.ScriptInstruction(p.Program[p.PC:])
		if cmd == nil {
			return false
		}

		switch cmd[0] {
		case agentclass.OpSetLocation:
			id := int(cmd[1])
			if g.locations == nil || id >= len(g.locations.Records) {
				return false
			}

			loc := g.locations.Records[id]
			if int(loc.V3) != g.region {
				return false
			}

			n.actor.X, n.actor.Y = float64(loc.V0), float64(loc.V1)
			n.walk = nil
		case agentclass.OpMoveToLocation:
			return g.moveNPC(n, cmd)
		case agentclass.OpWait: // fixed wait; don't guess at variable durations
			if cmd[1] != cmd[2] {
				return false
			}

			n.wait = max(0, int(cmd[1])-1)
		case agentclass.OpGoto:
			// Relocated jumps address program words, including idle look loops.
			p.PC = int(cmd[1])

			continue
		case agentclass.OpJumpToLoopPoint:
			if p.Loop >= len(p.Program) || p.Program[p.Loop] != agentclass.OpSetLoopPoint || p.Loop+1 == p.PC {
				return false
			}

			p.PC = p.Loop + 1

			continue
		case agentclass.OpSetLoopPoint:
			p.Loop = p.PC
			p.PC += len(cmd)

			continue
		case agentclass.OpScriptFrameEnd:
			if frame := n.storyFrame; frame != "" && n.sprites.frames[frame] == int(cmd[1]) {
				// Clear first: the callback can start a new frame on this actor.
				n.storyFrame = ""
				p.PC += len(cmd)
				e := g.talk.entries
				e.emit("NpcScriptFrameFinished", e.actors[n.name], story.Value{Type: 3, Text: frame})
			}

			return false
		case agentclass.OpVisible:
			// 0x4349df toggles the same hidden bit as the saved agent.
			p.Hidden = cmd[1] == 0
		case agentclass.OpSetSight:
			p.Sight = int(cmd[1])
			if n == &g.heroScript {
				g.heroSight = p.Sight
			}
		case agentclass.OpEvent:
			// 0x434b0b queues NpcScriptEvent(NPC, INTEGER). Advance before
			// dispatch: an event can redirect this actor to another frame.
			p.PC += len(cmd)

			if e := g.talk.entries; e != nil {
				if actor, ok := e.actors[n.name]; ok {
					e.emit("NpcScriptEvent", actor, story.Value{Type: 1, Bits: uint32(int16(cmd[1]))})
				}
			}

			return false
		case agentclass.OpLookAtNPC:
			id := int(cmd[1])
			if id == 0 {
				n.face(g.player.X, g.player.Y)
			} else {
				for _, other := range g.npcs[g.region] {
					if other.data.ID == id {
						n.face(other.actor.X, other.actor.Y)
						break
					}
				}
			}
		case agentclass.OpLookDirection:
			if cmd[1] < 16 {
				n.facing = int(cmd[1])
			}
		default: // frame boundary or unsupported action: never fall through
			return false
		}

		p.PC += len(cmd)

		return false
	}

	return false
}

func (g *Game) moveNPC(n *npc, cmd []uint16) bool {
	id := int(cmd[1])
	if g.locations == nil || id >= len(g.locations.Records) || n.data.WalkSpeed == 0 {
		return false
	}

	loc := g.locations.Records[id]
	if int(loc.V3) != g.region {
		return false
	}

	c := n.actor

	x, y := float64(loc.V0), float64(loc.V1)
	if c.X == x && c.Y == y {
		n.data.PC += len(cmd)
		n.walk, n.route = nil, nil

		return false
	}
	// A region reload can replace the grid between legs.
	if n.walk == nil || !n.walk.Moving() {
		n.walk = mover.New(g.walkGrid, collision.MoverMask, c.X, c.Y, float64(n.data.WalkSpeed))
	}

	if i := len(n.route) - 1; i >= 0 {
		x, y = float64(n.route[i].X), float64(n.route[i].Y)
	}

	dx, dy := n.walk.Walk(x, y)
	if dx == 0 && dy == 0 {
		// A blocked step is not arrival. A detour may initially lead away
		// from the destination, which the greedy walker cannot do.
		if n.storyFrame != "" {
			goal := image.Pt(int(loc.V0), int(loc.V1))
			n.route, _ = g.walkRoute(image.Pt(int(c.X), int(c.Y)), collision.MoverMask, func(p image.Point) bool { return p == goal })
		}

		return false
	}

	if len(n.route) > 0 && !n.walk.Moving() {
		n.route = n.route[:len(n.route)-1]
	}

	wasSeen := n.storyFrame != "" && g.heroSees(n)
	n.face(n.walk.X, n.walk.Y)
	c.X, c.Y = n.walk.X, n.walk.Y
	if wasSeen && !g.heroSees(n) {
		e := g.talk.entries
		e.emit("NpcDoesNotSee", e.actors["Hero"], e.actors[n.name])
	}

	return true
}
