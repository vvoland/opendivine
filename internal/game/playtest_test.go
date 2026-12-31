// SPDX-License-Identifier: GPL-3.0-only

//go:build playtest

package game

import (
	"testing"

	"gotest.tools/v3/assert"

	"grono.dev/opendivine/internal/game/character"
	"grono.dev/opendivine/internal/game/collision"
	"grono.dev/opendivine/internal/game/mover"
	"grono.dev/opendivine/pkg/assets/agentclass"
	"grono.dev/opendivine/pkg/assets/objects"
)

// Drive world clicks without polling hardware or waiting for the frame clock.
type playtest struct {
	t       *testing.T
	game    *Game
	objects map[string]int
	trace   []frame
}

type frame struct {
	X, Y       float64
	KeyX, KeyY float64
	HasDest    bool
	Moving     bool
}

func (p *playtest) step(hx, hy float64) frame {
	p.t.Helper()
	g := p.game
	g.stepMovement(hx, hy, heroWalkSpeed)
	f := frame{
		X: g.player.X, Y: g.player.Y,
		KeyX: hx, KeyY: hy,
		HasDest: g.hasDest, Moving: g.mover.Moving(),
	}

	p.trace = append(p.trace, f)
	if g.walkGrid.Blocked(int(f.X), int(f.Y), playerMask) {
		p.t.Fatalf("tick %d: entered a blocked cell at %+v", len(p.trace), f)
	}

	return f
}

func (p *playtest) logFailure() {
	if !p.t.Failed() {
		return
	}

	for i := max(0, len(p.trace)-8); i < len(p.trace); i++ {
		p.t.Logf("tick %d: %+v", i+1, p.trace[i])
	}

	for name, idx := range p.objects {
		p.t.Logf("%s: %+v", name, p.game.insts[idx])
	}
}

// Click the sprite rather than invoking the interaction directly. A distant
// click should still walk toward the object, and an obscured target should fail.
func (p *playtest) clickObject(name string) *objectInst {
	p.t.Helper()

	idx, ok := p.objects[name]
	if !ok {
		p.t.Fatalf("unknown fixture object %q", name)
	}

	in := &p.game.insts[idx]
	x := float64(in.X + in.SpriteW/2)

	y := float64(in.Y - in.Elev + in.SpriteH/2)
	if hit := p.game.objectAtWorld(x, y, true); hit != idx {
		p.t.Fatalf("click %q at (%g,%g) hit instance %d, want %d", name, x, y, hit, idx)
	}

	p.click(x, y)

	return in
}

// click advances until the player stops, including the tick of the click.
func (p *playtest) click(x, y float64) {
	p.t.Helper()
	p.game.clickWorld(x, y)

	for range 400 {
		f := p.step(0, 0)
		if !f.HasDest && !f.Moving {
			p.t.Logf("tick %d: click (%g,%g) stopped at (%g,%g)", len(p.trace), x, y, f.X, f.Y)
			return
		}
	}

	p.t.Fatalf("tick %d: click (%g,%g) timed out", len(p.trace), x, y)
}

const (
	corridorStart = 128
	corridorY     = 256
	corridorExit  = 416
)

func newCorridor(t *testing.T) *playtest {
	const (
		door = 320
		y    = corridorY
	)
	// One cell wide: the mover cannot slide around the closed door.
	grid := collision.NewGrid()
	for _, wallY := range []int{y - 32, y + 32} {
		grid.Stamp(collision.Cube{Y: wallY, XExtent: 640, Mask: collision.MaskStatic})
	}

	cat := objects.Object{FlagsA: objects.SDoor | objects.SClosed}
	in := objectInst{X: door, Y: y, SpriteW: 32, SpriteH: 32, ColliderIdx: 0}
	classifyInteraction(&in, &cat, cat.State())
	cube := collision.Cube{X: door, Y: y, XExtent: 31, Mask: objectMask(&cat, &in)}
	grid.Stamp(cube)
	g := &Game{
		catalog:      &objects.Catalog{Entries: []objects.Object{cat}},
		insts:        []objectInst{in},
		colliders:    []collider{{cube: cube, box: aabb{X: door, Y: y, W: 31, H: 1}}},
		walkGrid:     grid,
		player:       &character.Character{X: corridorStart, Y: y, ForceSlot: -1},
		mover:        mover.New(grid, playerMask, corridorStart, y, heroWalkSpeed),
		cameraFollow: true,
	}
	p := &playtest{t: t, game: g, objects: map[string]int{"door": 0}}
	t.Cleanup(p.logFailure)

	return p
}

func TestPlayExhaustion(t *testing.T) {
	t.Parallel()
	g := newCorridor(t).game
	g.player.Startup = &agentclass.HeroStats{MaxStamina: 10}
	g.staminaSpent = 10*staminaUnit - 5
	step := func() float64 {
		x := g.player.X
		g.stepMovement(1, 0, 2*heroWalkSpeed)

		return g.player.X - x
	}
	assert.Equal(t, step(), 2*heroWalkSpeed)
	assert.Equal(t, step(), heroWalkSpeed)
	assert.Equal(t, step(), heroWalkSpeed)
	g.stepMovement(0, 0, heroWalkSpeed)
	assert.Equal(t, step(), 2*heroWalkSpeed)
}

func TestPlayDoorTraversal(t *testing.T) {
	t.Parallel()
	first := traverseDoor(t)
	replay := traverseDoor(t)
	assert.DeepEqual(t, replay, first)
}

func traverseDoor(t *testing.T) []frame {
	p := newCorridor(t)
	player := p.game.player
	door := p.clickObject("door") // Too far to use: approach, don't open.
	x := float64(door.X)
	assert.Assert(t, !door.Open)
	assert.Assert(t, player.X >= x-32 && player.X < x)

	p.clickObject("door")
	assert.Assert(t, door.Open)
	p.click(corridorExit, corridorY)
	assert.Assert(t, player.X >= corridorExit-16 && player.X <= corridorExit+16)

	p.clickObject("door")
	assert.Assert(t, !door.Open)
	p.click(corridorStart, corridorY)
	assert.Assert(t, player.X >= x+32 && player.X < x+64)

	return p.trace
}

func TestPlayKeyboardCancelsWalk(t *testing.T) {
	t.Parallel()
	p := newCorridor(t)
	p.game.clickWorld(corridorExit, corridorY)
	east := p.step(0, 0)
	assert.Assert(t, east.X > corridorStart && east.HasDest)

	west := p.step(-1, 0)
	assert.Assert(t, west.X < east.X)

	for range 20 {
		idle := p.step(0, 0)
		assert.Equal(t, idle.X, west.X)
		assert.Equal(t, idle.Y, west.Y)
		assert.Assert(t, !idle.HasDest && !idle.Moving)
	}
}
