// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"fmt"
	"image"
	"log"
	"math"

	"grono.dev/opendivine/internal/game/character"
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
			n.attackTarget = nil
			p.PC = pc
			n.scripted = true
			n.wait, n.walk, n.route, n.approach = 0, nil, nil, nil
			log.Printf("NPC %q: start script frame %d", n.name, id)

			return true
		}
	}

	return false
}

// stepNPC returns whether the actor walked this tick. Yield after an action;
// limit control transfers so even an empty loop cannot stall the game.
func (g *Game) stepNPC(n *npc) bool {
	if n.attackTarget != nil && !n.data.Hidden {
		target := g.scriptTarget(*n.attackTarget)
		if target != nil && n.data.WalkSpeed > 0 {
			// Pursue the live target without advancing the script cursor.
			return g.walkNPC(n, nil, target.X, target.Y, cellPx/2)
		}
	}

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
			n.walk, n.route, n.approach = nil, nil, nil
			n.scripted = true
		case agentclass.OpMoveToLocation:
			return g.moveNPC(n, cmd)
		case agentclass.OpMoveToNPC, agentclass.OpMoveToNPCInRange, agentclass.OpFollowNPC:
			return g.approachNPC(n, cmd)
		case agentclass.OpRunning:
			n.scripted = true
			p.Running = cmd[1] != 0 && !p.CannotRun
		case agentclass.OpChangeAction, agentclass.OpLoopingAction:
			// 0x4339ce passes a one-shot flag only for change action.
			n.setAction(int(cmd[1]), cmd[0] == agentclass.OpLoopingAction)
			n.scripted = true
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
			n.scripted = true
		case agentclass.OpSetSight:
			n.scripted = true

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
			if target := g.scriptTarget(int(cmd[1])); target != nil {
				n.face(target.X, target.Y)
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

func (g *Game) scriptTarget(id int) *character.Character {
	if id == 0 {
		return g.player
	}

	for _, other := range g.npcs[g.region] {
		if other.data.ID == id {
			return other.actor
		}
	}

	return nil
}

func (g *Game) approachNPC(n *npc, cmd []uint16) bool {
	target := g.scriptTarget(int(cmd[1]))
	if target == nil || n.data.WalkSpeed == 0 {
		return false
	}

	// 0x4330f2 uses half the actor's sight; 0x433394 uses the explicit
	// distance. Both are in 32-pixel walk cells, not 64-pixel floor tiles.
	const step = cellPx / 2

	radius := n.data.Sight * step / 2
	if cmd[0] == agentclass.OpMoveToNPCInRange {
		radius = int(int16(cmd[2])) * step
	}

	if cmd[0] == agentclass.OpFollowNPC {
		// 0x42849d: catch up at a run, then walk again on arrival.
		distance := mover.OctDistance(target.X-n.actor.X, target.Y-n.actor.Y)
		if distance <= 128 {
			n.data.Running = false
		} else if distance >= 256 && !n.data.CannotRun {
			n.data.Running = true
		}

		return g.walkNPC(n, cmd, target.X, target.Y, 128)
	}

	// Keep the chosen cell until the target moves, even when a detour
	// changes the approach angle.
	pos := image.Pt(int(target.X), int(target.Y))
	if n.approach == nil || n.approach.target != pos {
		if n.walk != nil && n.walk.Moving() {
			return g.walkNPC(n, cmd, target.X, target.Y, 0)
		}

		from := image.Pt(int(n.actor.X), int(n.actor.Y))

		goal, ok := g.approachCell(from, pos, radius)
		if !ok {
			return false
		}

		n.route = nil
		n.approach = &npcApproach{target: pos, goal: goal}
	}

	goal := n.approach.goal

	return g.walkNPC(n, cmd, float64(goal.X), float64(goal.Y), 0)
}

type npcApproach struct{ target, goal image.Point }

func (g *Game) approachCell(from, target image.Point, radius int) (image.Point, bool) {
	const step = cellPx / 2

	angle := math.Atan2(float64(from.Y-target.Y), float64(from.X-target.X))
	ideal := image.Pt(int(float64(target.X)+float64(radius)*math.Cos(angle)), int(float64(target.Y)+float64(radius)*math.Sin(angle)))
	// 0x5719f0 expands from the target in UV order (0x655010). When an
	// open neighbour is outside the radius, the *current* cell competes
	// for the closest match to the projected point.
	u, v := collision.CellUV(target.X, target.Y)
	start := image.Pt((u-v)*step, v*step)
	queue := []image.Point{start}
	seen := map[image.Point]bool{start: true}
	directions := [...]image.Point{{step, -step}, {step, 0}, {-step, step}, {-step, 0}}
	best, distance := start, math.MaxInt

	for i := 0; i < len(queue); i++ {
		p := queue[i]
		for _, d := range directions {
			next := p.Add(d)
			if next.X < 0 || next.X >= worldXPx || next.Y < 0 || next.Y >= worldYPx ||
				seen[next] || g.walkGrid.Blocked(next.X, next.Y, collision.MoverMask) {
				continue
			}

			if approachDistance(next.Sub(target)) < radius {
				seen[next] = true
				queue = append(queue, next)
			} else if score := approachDistance(p.Sub(ideal)); score < distance {
				best, distance = p, score
			}
		}
	}

	// Keep the mover's subcell offset so a complete leg can land here.
	u, v = collision.CellUV(from.X, from.Y)

	return best.Add(from.Sub(image.Pt((u-v)*step, v*step))), distance != math.MaxInt
}

// The search at 0x571be6 truncates each term before comparing to the radius.
func approachDistance(delta image.Point) int {
	x, y := max(delta.X, -delta.X), max(delta.Y, -delta.Y)
	hi, lo := max(x, y), min(x, y)

	return hi + hi>>5 + hi>>7 + lo>>2 + lo>>3 + lo>>6 + lo>>7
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

	return g.walkNPC(n, cmd, float64(loc.V0), float64(loc.V1), 0)
}

// 0x43bce0 turns by up to two headings along the shorter arc. At a
// half-turn the engine takes the decreasing direction.
func (n *npc) turnToward(heading int) {
	delta := (heading-n.facing+24)%16 - 8
	n.facing = (n.facing + min(2, max(-2, delta)) + 16) % 16
}

func (g *Game) walkNPC(n *npc, cmd []uint16, x, y, radius float64) bool {
	n.scripted = true

	c := n.actor
	// The first step commits the new leg. Finish turning in place before
	// advancing along it, without restarting the walk cycle.
	if n.data.ID != 0 && n.walk != nil && n.walk.Moving() && n.facing != n.walk.Direction() {
		n.turnToward(n.walk.Direction())
		return true
	}

	if (n.walk == nil || !n.walk.Moving()) && mover.OctDistance(c.X-x, c.Y-y) <= radius {
		n.data.PC += len(cmd)
		n.walk, n.route, n.approach = nil, nil, nil

		return false
	}
	// A region reload can replace the grid between legs.
	if n.walk == nil || !n.walk.Moving() {
		speed := n.data.WalkSpeed
		if n.data.Running {
			speed *= 2
		}

		from := image.Pt(int(c.X), int(c.Y))
		if i := len(n.route) - 1; i >= 0 {
			// A door can close between legs. Never let the local stepper
			// substitute a different heading and then pop the missed step.
			p, next := image.Pt(collision.CellUV(from.X, from.Y)), n.route[i]

			dir := legDirection(p, image.Pt(collision.CellUV(next.X, next.Y)))
			if dir < 0 || !g.walkGrid.WalkableUV(p.X, p.Y, dir, collision.MoverMask) {
				n.route = nil
			}
		}

		// Fixed story destinations need a complete route before the first
		// step. The nearest open heading can lead into a dead end.
		if n.storyFrame != "" && radius == 0 && len(n.route) == 0 {
			n.route = g.npcRoute(from, image.Pt(int(x), int(y)))
			if len(n.route) == 0 {
				return false
			}
		}

		n.walk = mover.New(g.walkGrid, collision.MoverMask, c.X, c.Y, float64(speed))
	}

	goalX, goalY := x, y
	if i := len(n.route) - 1; i >= 0 {
		x, y = float64(n.route[i].X), float64(n.route[i].Y)
	}

	dx, dy := n.walk.Walk(x, y)
	if dx == 0 && dy == 0 {
		// Followers need any reachable cell in range, not the target's cell.
		if n.storyFrame != "" && radius > 0 && len(n.route) == 0 {
			n.route, _ = g.walkRoute(image.Pt(int(c.X), int(c.Y)), collision.MoverMask, func(p image.Point) bool {
				return mover.OctDistance(float64(p.X)-goalX, float64(p.Y)-goalY) <= radius
			})
		}

		return false
	}

	if len(n.route) > 0 && !n.walk.Moving() {
		n.route = n.route[:len(n.route)-1]
	}

	wasSeen := n.storyFrame != "" && g.heroSees(n)
	if c.Moving && n.data.ID != 0 {
		n.turnToward(n.walk.Direction())
	} else {
		n.face(n.walk.X, n.walk.Y)
	}

	c.X, c.Y = n.walk.X, n.walk.Y
	if wasSeen && !g.heroSees(n) {
		e := g.talk.entries
		e.emit("NpcDoesNotSee", e.actors["Hero"], e.actors[n.name])
	}

	return true
}
