// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"math"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"grono.dev/opendivine/internal/game/collision"
	"grono.dev/opendivine/internal/game/mover"
	"grono.dev/opendivine/pkg/assets/nsound"
	"grono.dev/opendivine/pkg/assets/objects"
	"grono.dev/opendivine/pkg/assets/story"
)

func (g *Game) Update() error {
	defer g.updateRoofs()

	g.highlightTick = (g.highlightTick + 1) % highlightPeriod

	if inpututil.IsKeyJustPressed(ebiten.KeyF3) {
		g.showDebug = !g.showDebug
	}

	if g.healing.message != "" {
		g.updateHealing()
		return nil
	}

	if g.talk.Active() {
		g.updateDialog()
		return nil
	}

	if g.cutaway != nil {
		if g.cutaway.playing != nil {
			g.updateDialog()
		}

		g.advanceObjectAnimations()
		g.stepMovement(0, 0, heroWalkSpeed)

		return nil
	}

	// Inventory panels consume input, not simulation ticks.
	panelInput := g.bag.drag != nil
	if panelInput {
		g.updateItemDrag()
	} else if !g.journal.open {
		panelInput = g.updateHUD() || g.updateInventory()
	}

	if !panelInput && len(g.bag.plates) == 0 && g.updateJournal() {
		return nil
	}

	if g.journal.open || (g.hud != nil && g.hud.paused) {
		return nil
	}

	if !panelInput && inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		return ebiten.Termination
	}

	g.advanceObjectAnimations()

	if inpututil.IsKeyJustPressed(ebiten.KeyF6) {
		g.hideShroud = !g.hideShroud
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyF7) {
		g.showFloors = !g.showFloors
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyF8) {
		g.showObjects = !g.showObjects
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyF10) {
		g.showColliders = !g.showColliders
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyF11) {
		g.showRegions = !g.showRegions
		if g.showRegions && !g.namedRegionsLoaded {
			g.loadNamedRegions()
		}
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyF12) {
		g.wantShot = true
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyF9) {
		g.cameraFollow = !g.cameraFollow
		if g.cameraFollow {
			g.camX, g.camY = g.player.X, g.player.Y
		}
	}
	// [ / ] cycle through anim slots.  \ disables the override
	// and returns to auto walk/idle.
	if inpututil.IsKeyJustPressed(ebiten.KeyBracketLeft) {
		s := g.player.ForceSlot
		if s < 0 {
			s = g.player.AnimSlot
		}

		s--
		if s < 0 {
			s = 18
		}

		g.player.ForceSlot = s
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyBracketRight) {
		s := g.player.ForceSlot
		if s < 0 {
			s = g.player.AnimSlot
		}

		s++
		if s > 18 {
			s = 0
		}

		g.player.ForceSlot = s
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyBackslash) {
		g.player.ForceSlot = -1
	}
	// Raw key heading (−1/0/+1 per axis); the stepper turns it into legs.
	hx, hy := 0.0, 0.0

	arrows := !slices.Contains(g.bag.plates, bagPlate)
	if ebiten.IsKeyPressed(ebiten.KeyW) || (arrows && ebiten.IsKeyPressed(ebiten.KeyArrowUp)) {
		hy -= 1
	}

	if ebiten.IsKeyPressed(ebiten.KeyS) || (arrows && ebiten.IsKeyPressed(ebiten.KeyArrowDown)) {
		hy += 1
	}

	if ebiten.IsKeyPressed(ebiten.KeyA) || (arrows && ebiten.IsKeyPressed(ebiten.KeyArrowLeft)) {
		hx -= 1
	}

	if ebiten.IsKeyPressed(ebiten.KeyD) || (arrows && ebiten.IsKeyPressed(ebiten.KeyArrowRight)) {
		hx += 1
	}

	mx, my := ebiten.CursorPosition()

	held := inpututil.MouseButtonPressDuration(ebiten.MouseButtonLeft)
	if panelInput {
		held = 0
	}

	if held == 1 && ebiten.IsKeyPressed(ebiten.KeyAlt) {
		if i := g.labelAt(g.objectLabels(), mx, my); i >= 0 {
			g.steering, g.useRoute, g.strike = false, nil, nil
			g.interactWithObject(&g.insts[i])

			held = 0
		}
	}

	running := g.mouseMove(mx, my, held)
	if g.talk.Active() {
		return nil
	}

	if g.controls.pressed(runKey) {
		g.alwaysRun = !g.alwaysRun
	}

	speed := heroWalkSpeed

	shift := ebiten.IsKeyPressed(ebiten.KeyShift)
	if g.cameraFollow {
		if shift || g.alwaysRun || (hx == 0 && hy == 0 && running) {
			speed *= 2
		}
	} else if shift {
		speed *= 4
	}

	g.stepMovement(hx, hy, speed)

	if in := g.bag.container; in != nil && g.interactionDistance(in) > useReach {
		g.closeContainer()
	}

	if _, scrollY := ebiten.Wheel(); scrollY != 0 && !panelInput {
		g.zoom *= 1.0 + 0.1*scrollY
		if g.zoom < 1.0/64.0 {
			g.zoom = 1.0 / 64.0
		}

		if g.zoom > 4.0 {
			g.zoom = 4.0
		}
	}

	g.updateShroud()
	g.updateRegionMusic()

	return nil
}

func (g *Game) clickWorld(wx, wy float64) {
	g.useRoute, g.strike = nil, nil

	covered := g.roofAt(wx, wy)
	if name := g.dialogNPCAt(wx, wy); !covered && name != "" {
		g.talkTo(name)
		return
	}

	g.steering = covered || !g.tryInteract(wx, wy)
	if g.steering {
		g.destX, g.destY = wx, wy
		g.hasDest = true
	}
}

func (g *Game) stepMovement(hx, hy, speed float64) {
	g.stepStoryEffects()
	g.tickTimers()
	g.advanceNPCs()

	if g.cutaway != nil {
		g.stepScene()
		return
	}

	wasdActive := hx != 0 || hy != 0
	if wasdActive {
		g.hasDest = false
		g.steering = false
		g.useRoute, g.strike = nil, nil
	}

	if g.cameraFollow {
		// Leg-based stepper (re_docs/formats/collide.md, internal/game/mover):
		// choose a goal, advance one leg-frame, then sync the sprite to the
		// mover. The mover owns a discrete occupancy cell advanced one cell
		// per leg, so there is no free-slide / floor()-of-position jitter.
		if s := g.player.Startup; s != nil && s.MaxStamina > 0 && g.staminaSpent >= s.MaxStamina*staminaUnit {
			speed = heroWalkSpeed
		}

		g.mover.Speed = speed

		var goalX, goalY float64

		active := false

		switch {
		case wasdActive:
			// Aim far along the held heading; each leg re-aims to the nearest
			// walkable 16-direction, which is what makes it slide along walls.
			goalX = g.mover.X + hx*4096
			goalY = g.mover.Y + hy*4096
			active = true
		case g.hasDest:
			goalX, goalY = g.destX, g.destY
			active = true
		}

		oldX, oldY := g.player.X, g.player.Y

		var vx, vy float64
		if g.hasDest && g.useRoute != nil {
			vx, vy = g.approachObject()
		} else if g.strike != nil {
			g.stepStrike()
		} else {
			vx, vy = g.mover.Update(goalX, goalY, active)
		}

		g.player.X = g.mover.X

		g.player.Y = g.mover.Y
		if g.strike == nil {
			g.player.Step(vx, vy, speed > heroWalkSpeed)

			if g.playSound != nil && g.player.Footfall() {
				g.playFootstep(speed > heroWalkSpeed)
			}
		}

		g.updateStamina(speed > heroWalkSpeed)
		// Click target reached or fully walled: stop retrying it.
		if g.hasDest && g.strike == nil && !wasdActive && vx == 0 && vy == 0 && !g.mover.Moving() {
			g.hasDest = false
		}
		// Follow the world position, independent of the hero's sprite bounds.
		g.camX, g.camY = g.player.X, g.player.Y
		if g.checkExitScene(oldX, oldY) {
			return
		}

		if g.checkSightScene() {
			return
		}

		g.checkGreeting()
	} else {
		// Free pan, slower at higher zoom for fine framing.
		g.camX = clamp(g.camX+hx*speed/g.zoom, 0, worldXPx)
		g.camY = clamp(g.camY+hy*speed/g.zoom, 0, worldYPx)
	}
}

const staminaUnit = 300

// Base rates from div.exe 0x441c3f, 0x442047 and 0x42af30. Below a
// quarter of maximum, the hero must stop moving to recover stamina.
func (g *Game) updateStamina(running bool) {
	s := g.player.Startup
	if s == nil || s.MaxStamina <= 0 {
		return
	}

	capacity := s.MaxStamina * staminaUnit
	switch {
	case !g.player.Moving:
		g.staminaSpent = max(0, g.staminaSpent-10)
	case running:
		g.staminaSpent = min(capacity, g.staminaSpent+5)
	case s.Stamina >= s.MaxStamina/4:
		g.staminaSpent = max(0, g.staminaSpent-5)
	}

	s.Stamina = (capacity - g.staminaSpent) / staminaUnit
}

func (g *Game) updateShroud() {
	heroSight := g.heroSight
	if heroSight == 0 {
		heroSight = 14 // fallback if startup data is unavailable
	}

	s := g.shrouds[g.region]
	step := byte(1)

	if s == nil {
		s = loadShroud(g.gameDir, g.region)
		g.shrouds[g.region] = s
		// Start with a visible spawn, including in single-frame screenshots.
		step = fullDarkness
	}

	s.setRegion(g.shroudRegion())

	cx := int(math.Floor(g.player.X / cellPx))
	cy := int(math.Floor(g.player.Y / cellPx))
	s.reveal(cx, cy, heroSight, step)
}

func (g *Game) screenToWorld(mx, my int) (float64, float64) {
	return (float64(mx)-float64(g.winW)/2)/g.zoom + g.camX + g.effects.shakeX,
		(float64(my)-float64(g.winH)/2)/g.zoom + g.camY + g.effects.shakeY
}

// mouseMove steers while the button is down and reports whether to run.
// Releasing leaves a fixed click-to-walk destination.
func (g *Game) mouseMove(mx, my, heldTicks int) bool {
	if heldTicks == 0 {
		g.steering = false
		return false
	}

	wx, wy := g.screenToWorld(mx, my)

	if heldTicks == 1 {
		g.clickWorld(wx, wy)
	} else if g.steering {
		g.destX, g.destY = wx, wy
		g.hasDest = true
	}

	if !g.steering {
		return false
	}

	// 0x4a6360 measures screen pixels from the viewport center, not the hero.
	dx, dy := mx-g.winW/2, my-g.winH/2
	radius := 3 * g.winH / 8

	return dx*dx+dy*dy > radius*radius
}

// useReach is how close (world px) the player's foot must be to an interactive
// object to use it — roughly 1.5 cells.
const useReach = 96.0

// tryInteract uses the interactive object nearest the click point, if the
// player is within reach of it. Returns true when it handled the click so the
// caller skips click-to-walk.
//
// Standalone teleport traps take precedence over the door toggle.
func (g *Game) tryInteract(wx, wy float64) bool {
	// Pick the topmost interactive object whose rendered sprite contains the
	// click. This matches what the player sees; falling back to the old foot
	// radius only covers objects whose sprite dimensions could not be loaded.
	best := g.objectAtWorld(wx, wy, true)
	if best < 0 {
		return false
	}

	return g.interactWithObject(&g.insts[best])
}

func (g *Game) interactWithObject(in *objectInst) bool {
	if g.strikeBlocked(in, int(g.player.X), int(g.player.Y)) {
		g.routeToObject(in)
		return true
	}
	// Distant doors still require a second click.
	if g.interactionDistance(in) > useReach {
		return ((in.pickup || in.transforms() || in.contents != nil) && !in.locked() || g.canStrike(in)) && g.routeToObject(in)
	}

	if dest := in.landing; dest != nil {
		if in.locked() || g.walkGrid.Blocked(dest.X, dest.Y, playerMask) {
			return true
		}

		// Discard the current walking leg as well as the click target.
		g.hasDest = false
		g.useRoute = nil
		g.player.X, g.player.Y = float64(dest.X), float64(dest.Y)
		g.mover = mover.New(g.walkGrid, playerMask, g.player.X, g.player.Y, heroWalkSpeed)
		g.camX, g.camY = g.player.X, g.player.Y
		g.objectSound(in.ObjID, nsound.Use)

		return true
	}

	g.interact(in, g.canStrike(in))
	// Consume clicks on unsupported objects without changing their state.
	return true
}

func (g *Game) canStrike(in *objectInst) bool {
	return in.breakable && g.player != nil && g.player.Combat
}

func (g *Game) interact(in *objectInst, strike bool) {
	if strike {
		if g.canStrike(in) {
			g.mover.Update(0, 0, false)
			g.strike, g.hasDest = in, true
		}

		return
	}

	if in.pickup {
		g.collect(in)
		return
	}

	g.useObject(in)
}

func (g *Game) useObject(in *objectInst) {
	if in.ToggleCollider {
		g.toggleDoor(in)
		return
	}

	if in.locked() {
		return
	}

	if in.contents != nil {
		g.openContainer(in)
	}

	if next, ok := in.state.Transform(); ok {
		id := in.ObjID
		if g.transformObject(in, next, false) && in != g.bag.container {
			g.objectSound(id, nsound.Use)
		}
	}
}

func (g *Game) stepStrike() {
	in := g.strike
	if !g.player.Combat || g.interactionDistance(in) > useReach || g.strikeBlocked(in, int(g.player.X), int(g.player.Y)) {
		g.strike = nil
		return
	}

	x, y := in.X+in.SpriteW/2, in.Y+in.SpriteH/2
	if !g.player.Attack(float64(x)-g.player.X, float64(y)-g.player.Y) {
		return
	}

	g.strike = nil
	if next, ok := g.catalog.BreakTarget(in.ObjID); ok {
		final := g.catalog.Entries[next].BreakAnimationIndex == 0

		id := in.ObjID
		if g.transformObject(in, next, final) {
			g.objectSound(id, nsound.Break)
			// 0x42b50b: follow a hit with use (command 0x11), not another attack.
			g.useObject(in)
		}
	}
}

func (g *Game) transformObject(in *objectInst, next int, broken bool) bool {
	if next <= 0 || next >= len(g.catalog.Entries) || next == in.ObjID ||
		(in.ColliderIdx >= 0 && (g.collide0 == nil || next >= len(g.collide0.Records))) {
		return false
	}

	g.replaceKind(in, next, broken)
	g.setObjectKind(in)

	if in.ColliderIdx >= 0 {
		c := &g.colliders[in.ColliderIdx]
		g.walkGrid.Unstamp(c.cube)
		*c = g.stampObject(in, objectMask(&g.catalog.Entries[next], in))
	}

	g.recordObject(in)

	if in.storyIndex != 0 && g.talk.entries != nil {
		e := g.talk.entries
		object, known := e.Lookup(story.SymbolObject, in.storyIndex-1)

		class, found := e.Lookup(story.SymbolObjectClass, uint32(next))
		if known && found {
			e.emit("ObjectTransformed", object, class)
		}
	}

	return true
}

func (g *Game) interactionDistance(in *objectInst) float64 {
	return g.interactionDistanceAt(in, g.player.X, g.player.Y)
}

func (g *Game) interactionDistanceAt(in *objectInst, x, y float64) float64 {
	if in.ColliderIdx >= 0 && in.ColliderIdx < len(g.colliders) {
		return pointAABBDistance(x, y, g.colliders[in.ColliderIdx].box)
	}

	w, h := in.SpriteW, in.SpriteH
	if (w <= 0 || h <= 0) && g.objReader != nil {
		if e, err := g.objReader.Entry(in.ObjID); err == nil {
			w = int(e.Width)
			h = int(e.Height)
		}
	}

	if w > 0 && h > 0 {
		return pointAABBDistance(x, y, aabb{
			X: in.X,
			Y: in.Y - in.Elev,
			W: w,
			H: h,
		})
	}

	return math.Hypot(float64(in.X)-x, float64(in.Y)-y)
}

func pointAABBDistance(px, py float64, box aabb) float64 {
	minX := float64(box.X)
	maxX := float64(box.X + box.W)
	minY := float64(box.Y)
	maxY := float64(box.Y + box.H)

	dx := 0.0
	if px < minX {
		dx = minX - px
	} else if px > maxX {
		dx = px - maxX
	}

	dy := 0.0
	if py < minY {
		dy = minY - py
	} else if py > maxY {
		dy = py - maxY
	}

	return math.Hypot(dx, dy)
}

func (g *Game) objectAtWorld(wx, wy float64, interactiveOnly bool) int {
	return g.pickObject(wx, wy, func(in *objectInst) bool {
		return !interactiveOnly || in.Interactive || g.canStrike(in)
	})
}

func (g *Game) pickObject(wx, wy float64, eligible func(*objectInst) bool) int {
	best := -1

	for i := range g.insts {
		in := &g.insts[i]
		if in.hidden() || !eligible(in) {
			continue
		}

		if !g.objectContainsWorld(in, wx, wy) {
			continue
		}

		best = i
	}

	return best
}

func (g *Game) objectContainsWorld(in *objectInst, wx, wy float64) bool {
	id, w, h := in.ObjID, in.SpriteW, in.SpriteH
	x, y := float64(in.X), float64(in.Y-in.Elev)
	// Keep a stable click target for flickering lights.
	if f, ok := g.objectAnimationFrame(in); ok && in.state.Flags&objects.SLight == 0 {
		id, w, h = int(f.ImageIndex), int(f.Width), int(f.Height)
		x += float64(f.OffsetX)
		y += float64(f.OffsetY)
	}

	if (w <= 0 || h <= 0) && g.objReader != nil {
		if e, err := g.objReader.Entry(id); err == nil {
			w = int(e.Width)
			h = int(e.Height)
		}
	}

	if w > 0 && h > 0 {
		if wx < x || wx >= x+float64(w) || wy < y || wy >= y+float64(h) {
			return false
		}

		if (in.transforms() || in.breakable) && g.objReader != nil {
			return g.spriteHit(id, int(wx-x), int(wy-y))
		}

		return true
	}

	const footHitR2 = 28.0 * 28.0

	dx := float64(in.X) - wx
	dy := float64(in.Y) - wy

	return dx*dx+dy*dy < footHitR2
}

// toggleDoor switches a door between open and closed. State
// changes re-rasterize the object's cube with a freshly derived mask —
// the engine's remove+add on CObject::Use (re_docs/formats/collide.md)
// — so an open door stamps nothing and a closed one blocks again.
// sb_locked gates opening outright (key-based unlocking is not wired
// yet). A door is never closed onto the player.
func (g *Game) toggleDoor(in *objectInst) {
	if in.locked() && !in.Open {
		return
	}

	if in.Open && in.ColliderIdx >= 0 && g.playerOnCollider(in.ColliderIdx) {
		return
	}

	in.Open = !in.Open

	if in.Open {
		g.objectSound(in.ObjID, nsound.Use)
	} else {
		g.objectSound(in.ObjID, nsound.Close)
	}

	in.state.Flags ^= objects.SClosed
	if in.ordinal != 0 {
		if g.changedDoors == nil {
			g.changedDoors = make(map[placement]bool)
		}

		key := placement{g.region, in.ordinal}
		if g.changedDoors[key] {
			delete(g.changedDoors, key)
		} else {
			g.changedDoors[key] = true
		}
	}

	g.restampDoor(in)
}

func (g *Game) restampDoor(in *objectInst) {
	if in.ColliderIdx >= 0 {
		c := &g.colliders[in.ColliderIdx]
		g.walkGrid.Unstamp(c.cube)

		var cat *objects.Object
		if g.catalog != nil && in.ObjID >= 0 && in.ObjID < len(g.catalog.Entries) {
			cat = &g.catalog.Entries[in.ObjID]
		}

		c.cube.Mask = objectMask(cat, in)
		g.walkGrid.Stamp(c.cube)
	}
}

// playerOnCollider reports whether the player stands on a cell of the
// collider's stamp rectangle, so a door can't be closed onto the
// player (the engine's movers are cell-granular, so cell membership is
// the natural test).
func (g *Game) playerOnCollider(idx int) bool {
	return g.colliders[idx].cube.ContainsCell(int(g.player.X), int(g.player.Y))
}

// playerMask is what player movement tests candidate cells with. The
// engine's behaviour steppers use mask 0x13 (static | player-block |
// agent occupancy); we additionally include the closed-door bit so the
// player cannot walk through a closed unlocked door — the original
// gameplay clearly blocks there, but the exact mask the player path
// uses is not pinned in collide.md yet (the stepper mask is).
const playerMask = collision.MoverMask | collision.MaskDoorClosed

// heroWalkSpeed is the hero's base walk speed in world pixels per tick.
const heroWalkSpeed = 4.0

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}

	if v > hi {
		return hi
	}

	return v
}
