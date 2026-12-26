// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"fmt"
	"log"

	"grono.dev/opendivine/internal/game/collision"
	"grono.dev/opendivine/internal/game/mover"
)

// Program words include operands, which can themselves equal a frame marker.
// Walk only instruction boundaries (re_docs/npc-ai.md, widths at 0x64a7b0).
// Recognizing a width does not mean we can execute the command.
func npcInstruction(code []uint16) []uint16 {
	if len(code) == 0 {
		return nil
	}

	var width int

	switch code[0] {
	case 7, 12, 81, 82, 86, 90, 103, 106, 116:
		width = 1
	case 1, 2, 3, 13, 18, 23, 28, 78, 79, 85, 91, 92, 95, 98, 100, 107, 109, 111, 115, 119, 122:
		width = 2
	case 4, 8, 43, 80, 87, 88, 99, 101, 121:
		width = 3
	default:
		return nil
	}

	if len(code) < width {
		return nil
	}

	return code[:width]
}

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
		cmd := npcInstruction(p.Program[pc:])
		if cmd == nil {
			break
		}

		pc += len(cmd)
		if cmd[0] == 78 && int(cmd[1]) == id {
			p.PC = pc
			n.wait, n.walk = 0, nil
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

		cmd := npcInstruction(p.Program[p.PC:])
		if cmd == nil {
			return false
		}

		switch cmd[0] {
		case 1: // set location (a transfer, unlike a walk)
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
		case 2: // move to location
			return g.moveNPC(n, int(cmd[1]))
		case 4: // fixed wait; don't guess at variable durations
			if cmd[1] != cmd[2] {
				return false
			}

			n.wait = max(0, int(cmd[1])-1)
		case 7: // jump to loop point
			if p.Loop >= len(p.Program) || p.Program[p.Loop] != 12 || p.Loop+1 == p.PC {
				return false
			}

			p.PC = p.Loop + 1

			continue
		case 12:
			p.Loop = p.PC
			p.PC++

			continue
		case 95: // look at agent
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
		case 98: // look direction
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

func (g *Game) moveNPC(n *npc, id int) bool {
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
		n.data.PC += 2
		n.walk = nil

		return false
	}
	// A region reload can replace the grid between legs.
	if n.walk == nil || !n.walk.Moving() {
		n.walk = mover.New(g.walkGrid, collision.MoverMask, c.X, c.Y, float64(n.data.WalkSpeed))
	}

	dx, dy := n.walk.Walk(x, y)
	if dx == 0 && dy == 0 {
		// A blocked step is not arrival. Retry after the world changes.
		return false
	}

	n.face(n.walk.X, n.walk.Y)
	c.X, c.Y = n.walk.X, n.walk.Y

	return true
}
