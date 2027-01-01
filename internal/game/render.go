// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"bytes"
	_ "embed"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"log"
	"math"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"grono.dev/opendivine/internal/game/character"
	"grono.dev/opendivine/internal/game/collision"
	"grono.dev/opendivine/pkg/assets/assetid"
	"grono.dev/opendivine/pkg/assets/objects"
)

func (g *Game) visibleShroud() *shroud {
	// SetRenderShroud changes visibility, not exploration.
	if g.hideShroud || (g.cutaway != nil && g.cutaway.hideShroud) {
		return nil
	}

	return g.shrouds[g.region]
}

func (g *Game) hoverObjectAt(wx, wy float64) int {
	if g.roofAt(wx, wy) {
		return -1
	}

	if s := g.visibleShroud(); s != nil && s.opaqueAt(wx, wy) {
		return -1
	}

	if g.dialogNPCAt(wx, wy) != "" {
		return -1
	}

	return g.objectAtWorld(wx, wy, false)
}

func (g *Game) worldInputAt(mx, my int) bool {
	if !g.showObjects || g.cutaway != nil || g.talk.Active() || g.journal.open || g.bag.drag != nil {
		return false
	}

	if _, pt := g.plateAt(mx, my); pt.X >= 0 {
		return false
	}

	if g.hud != nil {
		_, _, _, pt := g.hudPosition(mx, my)
		if pt.In(g.hud.back.Bounds()) {
			return false
		}
	}

	return true
}

func (g *Game) worldTargetAt(mx, my int) int {
	if !g.worldInputAt(mx, my) {
		return -1
	}

	wx, wy := g.screenToWorld(mx, my)
	if g.roofAt(wx, wy) {
		return -1
	}

	if s := g.visibleShroud(); s != nil && s.opaqueAt(wx, wy) {
		return -1
	}

	if g.dialogNPCAt(wx, wy) != "" {
		return -1
	}

	// 0x4a49e6: an object can have a description even without a click action.
	if g.catalog == nil {
		return g.objectAtWorld(wx, wy, true)
	}

	return g.pickObject(wx, wy, func(in *objectInst) bool {
		return in.state.Flags&(objects.SMove|objects.SWorldUse|objects.SUseOn) != 0 ||
			in.ObjID >= 0 && in.ObjID < len(g.catalog.Entries) && g.catalog.Entries[in.ObjID].HasSB(objects.SBShowInObjectBox)
	})
}

//go:embed highlight.kage
var highlightSource []byte

// Wine captures of the bedside pulse show peaks about 470 ms apart and
// eight red steps in RGB565. Apply the tint only to the sprite's pixels.
const highlightPeriod = 19 // 40 Hz ticks

// div.exe 0x583940 clips the line from the hero to the center of the
// object's footprint in (x+y, y) space before measuring the distance.
func (g *Game) inHighlightRange(in *objectInst) bool {
	const reach = 64 // normal hover, 0x4a723f
	if g.collide0 == nil || in.ObjID >= len(g.collide0.Records) {
		return g.interactionDistance(in) <= reach
	}

	c := g.objectCube(in, 0)
	x, y := int(g.player.X), int(g.player.Y)
	u, v := x+y, y
	half := c.Width / 2

	centerX := c.X + (half+c.XExtent)/2
	if half != c.XExtent {
		centerX = c.X + (half+c.XExtent-1)/2
	}

	centerY := c.Y - half + half/2
	du, dv := centerX+centerY-u, centerY-v

	// 0x4f8290 clips the vertical coordinate first, using integer division.
	if edge := min(c.Y, max(c.Y-half, v)); edge != v && dv != 0 {
		u += (edge - v) * du / dv
		v = edge
	}

	if edge := min(c.X+c.Y+c.XExtent, max(c.X+c.Y, u)); edge != u && du != 0 {
		v += (edge - u) * dv / du
		u = edge
	}

	// 0x40ecb0 truncates each term separately at the range boundary.
	dx, dy := max(u-v-x, x-(u-v)), max(v-y, y-v)
	hi, lo := max(dx, dy), min(dx, dy)

	return hi+hi/32+hi/128+lo/4+lo/8+lo/64+lo/128 <= reach
}

func (g *Game) objectTint(in *objectInst) [3]float32 {
	level := float64(min(g.highlightTick, highlightPeriod-g.highlightTick)) / (highlightPeriod / 2)
	// 0x4a71b4..0x4a72cb passes equal green and blue intensities,
	// reducing both from 0.5 to 0.125 outside the highlight radius.
	red := float32(math.Round(8*level) / 31)

	gb := red
	if !g.inHighlightRange(in) {
		gb /= 4
	}

	return [3]float32{red, gb, gb}
}

func tipSize(lines []tipRow, scale int) image.Point {
	w := 0
	for _, line := range lines {
		w = max(w, line.font.width(line.text))
	}

	return image.Pt(w+12, len(lines)*11+10).Mul(scale)
}

func (g *Game) drawObjectTip(dst *ebiten.Image, cursor image.Point, lines []tipRow, carried bool) {
	if len(lines) == 0 {
		return
	}

	k := int(uiScale(g.winW, g.winH))
	size := tipSize(lines, k)
	x := max(0, min(cursor.X, g.winW-size.X))

	y := cursor.Y + 35*k
	if carried || y+size.Y > g.winH {
		y = max(0, cursor.Y-size.Y)
	}

	drawTipBox(dst, image.Rectangle{Max: size}.Add(image.Pt(x, y)), lines, k)
}

func drawTipBox(dst *ebiten.Image, box image.Rectangle, lines []tipRow, k int) {
	vector.FillRect(dst, float32(box.Min.X), float32(box.Min.Y), float32(box.Dx()), float32(box.Dy()), color.NRGBA{0, 0, 0, 155}, false)

	for i, line := range lines {
		offset := 5 + i*11
		if i == 0 {
			offset = 3
		}

		left := box.Min.X + (box.Dx()/k/2-line.font.width(line.text)/2)*k
		line.font.leftScaled(dst, float64(left), float64(box.Min.Y+offset*k), float64(k), line.text)
	}
}

// Flatten the player's equipment and body before applying translucency so
// overlapping layers never show through one another.
func (g *Game) composePlayer(left, top float64) bool {
	c := g.player

	size := image.Pt(c.CompMaxWidth, c.CompMaxHeight)
	if size.X <= 0 || size.Y <= 0 {
		return false
	}

	if g.playerFrame == nil || g.playerFrame.Bounds().Size() != size {
		g.playerFrame = ebiten.NewImage(size.X, size.Y)
	} else {
		g.playerFrame.Clear()
	}

	return c.Draw(g.playerFrame, 1, func(x, y float64) (float64, float64) {
		return x - left, y - top
	})
}

func (g *Game) Draw(screen *ebiten.Image) {
	// Visible world rectangle in native pixels.
	halfW := float64(g.winW) / 2.0 / g.zoom
	halfH := float64(g.winH) / 2.0 / g.zoom
	camX, camY := g.camX+g.effects.shakeX, g.camY+g.effects.shakeY
	viewMinX := camX - halfW
	viewMinY := camY - halfH
	viewMaxX := camX + halfW
	viewMaxY := camY + halfH

	worldToScreen := func(wx, wy float64) (float64, float64) {
		return (wx-camX)*g.zoom + float64(g.winW)/2.0,
			(wy-camY)*g.zoom + float64(g.winH)/2.0
	}

	// Floor tiles, cells sorted by (Y, X), binary-search first visible row.
	floorDrawn := 0

	firstRow := sort.Search(len(g.cells), func(i int) bool {
		return float64(g.cells[i].CellY)+cellPx > viewMinY
	})
	for i := firstRow; i < len(g.cells) && g.showFloors; i++ {
		c := g.cells[i]

		cy := float64(c.CellY)
		if cy > viewMaxY {
			break
		}

		cx := float64(c.CellX)
		if cx+cellPx < viewMinX || cx > viewMaxX {
			continue
		}

		sx, sy := worldToScreen(cx, cy)
		// Tile 0 is dirt (not void); DO draw it.
		if c.FloorID != assetid.VoidTile {
			if tile := g.floorTile(c.FloorID); tile != nil {
				op := &ebiten.DrawImageOptions{}
				op.GeoM.Scale(g.zoom, g.zoom)
				op.GeoM.Translate(sx, sy)
				screen.DrawImage(tile, op)

				floorDrawn++
			}
		}
		// Overlay tile (secondary 64×64 tile from imagelist 2, roads, stains,
		// decals) drawn on top of the floor. -1 = none.
		if c.OverlayID >= 0 {
			if otile := g.floorTile(c.OverlayID); otile != nil {
				op := &ebiten.DrawImageOptions{}
				op.GeoM.Scale(g.zoom, g.zoom)
				op.GeoM.Translate(sx, sy)
				screen.DrawImage(otile, op)
			}
		}
	}

	// Objects, already sorted by (Y, Layer) in loadRegion.
	//
	// Engine-traced render formula (div.exe:0x004a3070 + FUN_005830c0):
	//
	//   tlY = worldY - layer
	//
	// The 10-bit Layer field in world.x<n>'s ord_kind encodes the
	// cumulative pixel elevation of the object:
	// 0 for floor-level objects,
	// +z_height per stacked SBPutOn surface (table=41, shelf, etc), and the
	// on-top item's own offset.
	//
	// Objects + player are drawn together with painter's-algorithm Y-sort so
	// walls in front of the player hide his lower half and walls behind don't.
	//
	// Player sort key = (Layer=0, playerY) matches floor-level objects. Build
	// the list of characters to Y-sort with world objects.
	type charDraw struct {
		c    *character.Character
		done bool
	}

	chars := []charDraw{{c: g.player}}
	for _, actor := range g.npcs[g.region] {
		c := actor.actor
		// Cull before appending: the fallback pass draws every character
		// that was not emitted by the visible-object sort.
		if !actor.inView(viewMinX, viewMinY, viewMaxX, viewMaxY) {
			continue
		}

		chars = append(chars, charDraw{c: c})
	}

	mx, my := ebiten.CursorPosition()
	target := g.worldTargetAt(mx, my)

	var labels []objectLabel
	if ebiten.IsKeyPressed(ebiten.KeyAlt) {
		labels = g.objectLabels()
		if idx := g.labelAt(labels, mx, my); idx >= 0 {
			target = idx
		}
	}

	labelHover := false
	objDrawn := 0

	// drawInst emits a single objectInst (only if the sprite decoded), shared
	// between the back-emit pass and the topo pass.
	// Returns the world Y the engine would use for ordering (used by character
	// interleave).
	drawInst := func(idx int) {
		in := g.insts[idx]

		img, offsetX, offsetY := g.objectImage(in)
		if img == nil {
			return
		}

		w := float64(img.Bounds().Dx())
		h := float64(img.Bounds().Dy())
		tlX := float64(in.X + offsetX)

		tlY := float64(in.Y - in.Elev + offsetY)
		if tlX+w < viewMinX || tlX > viewMaxX || tlY+h < viewMinY || tlY > viewMaxY {
			return
		}

		sx, sy := worldToScreen(tlX, tlY)
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Scale(g.zoom, g.zoom)
		op.GeoM.Translate(sx, sy)

		// 0x4a7196: only movable or world-usable objects light up.
		if idx == target && in.state.Flags&(objects.SMove|objects.SWorldUse) != 0 {
			highlight := &ebiten.DrawRectShaderOptions{GeoM: op.GeoM, Uniforms: map[string]any{"Tint": g.objectTint(&in)}}
			highlight.Images[0] = img
			screen.DrawRectShader(int(w), int(h), g.highlightShader, highlight)
		} else {
			screen.DrawImage(img, op)
		}

		objDrawn++
	}

	var (
		heroOp    ebiten.DrawImageOptions
		heroReady bool
	)

	if g.showObjects {
		// Per-frame depth-sort following CSpriteSorter::Render
		// (div.exe:0x00547000): topological pass over the visible sprites with
		// overlap-gated pairwise compares (sort.go).
		//
		// 1. Cull to visible instances.
		// 2. Build a 7-int sort record per visible sprite from its
		//    collide.<n> + world (X,Y,layer) data.
		// 3. For each pair of overlapping AABBs run FUN_00546e40 to create
		// directed edges; DFS-emit.
		//
		// The engine's back-emit pass at z=30000 (FUN_00547000 lines
		// 0x00547042..0x00547080) is exclusively for blood decals laying flat
		// after their animation ends.
		// We do not implement gore yet, so all visible sprites flow through the
		// topo sort.
		//
		// Characters are queued INTO the same sort list (the engine adds them
		// as ordinary sprites sprite sorter.
		// Synthesise a per-character cube: the foot is at the world (X, Y), the
		// cube is a small footprint (matches the 12-px collision cube in
		// playerBlocked), and ZHeight is the composite-frame full vertical
		// extent so the bbox-mid r[3] places the character correctly relative
		// to walls / trees.
		visible := make([]sortRecord, 0, 256)

		// Append characters first so they participate in the topo sort.
		// Synthetic cube: foot at world (X,Y), 12-px square footprint (matches
		// playerBlocked), height = CompMaxHeight (full sprite vertical extent).
		// Layer = 0.
		for ci := range chars {
			c := chars[ci].c
			if c == nil {
				continue
			}

			const cubeHalfW = 6

			zH := c.CompMaxHeight
			if zH <= 0 {
				zH = 32
			}

			tlX := c.X - float64(c.ClassAnchorX)
			tlY := c.Y - float64(c.ClassAnchorY)
			brX := tlX + float64(c.CompMaxWidth)

			brY := tlY + float64(c.CompMaxHeight)
			if brX < viewMinX || tlX > viewMaxX || brY < viewMinY || tlY > viewMaxY {
				continue
			}

			if ci == 0 && g.composePlayer(tlX, tlY) {
				heroReady = true

				heroOp.GeoM.Scale(g.zoom, g.zoom)
				heroOp.GeoM.Translate(worldToScreen(tlX, tlY))
			}
			// Engine formulas with AnchorX=AnchorY=0:
			//   imgRec[+0x10] = 0 + cubeW/2 + worldX = wX + cubeHalfW
			//   imgRec[+0x12] = 0 - cubeW/2 + worldY = wY - cubeHalfW
			isoX := cubeHalfW + int(c.X)
			topY := -cubeHalfW + int(c.Y)
			rec := sortRecord{inst: -(ci + 1)}
			rec.r[0] = isoX + topY
			rec.r[1] = (cubeHalfW * 2) + rec.r[0]
			rec.r[2] = topY
			rec.r[3] = cubeHalfW + topY
			rec.r[4] = 0
			rec.r[5] = zH
			rec.r[6] = -(ci + 1)
			rec.bboxX1 = int(tlX)
			rec.bboxY1 = int(tlY)
			rec.bboxX2 = int(brX)
			rec.bboxY2 = int(brY)
			visible = append(visible, rec)
		}

		for idx := range g.insts {
			in := &g.insts[idx]
			if in.hidden() {
				continue
			}

			img, offsetX, offsetY := g.objectImage(*in)
			if img == nil {
				continue
			}

			w := img.Bounds().Dx()
			h := img.Bounds().Dy()
			tlX := float64(in.X + offsetX)

			tlY := float64(in.Y - in.Elev + offsetY)
			if tlX+float64(w) < viewMinX || tlX > viewMaxX ||
				tlY+float64(h) < viewMinY || tlY > viewMaxY {
				continue
			}
			// Pull AnchorX/AnchorY/XExtent/ZHeight/Width from collide.0.
			// Width here is the cube's Y-axis extent (used for bbox
			// mid-Y), AnchorX/Y are the sprite-local foot offsets.
			var anchorX, anchorY, xExtent, zHeight, cubeW int

			if g.collide0 != nil && in.ObjID >= 0 && in.ObjID < len(g.collide0.Records) {
				cr := g.collide0.Records[in.ObjID]
				anchorX = int(cr.AnchorX)
				anchorY = int(cr.AnchorY)
				xExtent = int(cr.XExtent)
				zHeight = int(cr.ZHeight)
				cubeW = int(cr.Width)
			}

			rec := sortRecord{inst: idx}
			// Per FUN_0059c7e0 at div.exe:0x0059c9c2..0x0059c9d4 the
			// runtime mirrors are imgRec[+0x10]=AnchorX+W/2+worldX,
			// imgRec[+0x12]=AnchorY-W/2+worldY, imgRec[+0x14]=Z.
			isoX := anchorX + cubeW/2 + in.X
			topY := anchorY - cubeW/2 + in.Y
			rec.r[0] = isoX + topY
			rec.r[1] = xExtent + rec.r[0]
			rec.r[2] = topY
			rec.r[3] = cubeW/2 + topY
			rec.r[4] = in.Elev
			rec.r[5] = zHeight
			rec.r[6] = idx
			// World AABB used by the overlap gate.  We use sprite
			// extent (top-left + W/H in our render-model coords).
			rec.bboxX1 = int(tlX)
			rec.bboxY1 = int(tlY)
			rec.bboxX2 = int(tlX) + w
			rec.bboxY2 = int(tlY) + h
			visible = append(visible, rec)
		}

		// Build edges and DFS-emit.
		for i := range visible {
			a := &visible[i]
			for j := range visible {
				if i == j {
					continue
				}

				b := &visible[j]
				if !aabbOverlap(a.bboxX1, a.bboxY1, a.bboxX2, a.bboxY2,
					b.bboxX1, b.bboxY1, b.bboxX2, b.bboxY2) {
					continue
				}
				// FUN_00546e40 returns +1 if a is in front, -1 if b is in
				// front.
				// FUN_00546ec0 visits a node's deps BEFORE blitting it, so deps
				// are drawn first (behind).
				// If a is in front of b, then b is behind a, so a depends on b,
				// visit b first when emitting a, so a draws on top of b.
				if compareSortRecords(a, b) == 1 {
					a.deps = append(a.deps, j)
				}
			}
		}

		// DFS-emit (FUN_00546ec0). Visit deps before emitting the
		// node; "visited" guards against cycles.
		var emit func(int)

		emit = func(k int) {
			v := &visible[k]
			if v.visited {
				return
			}

			v.visited = true
			for _, d := range v.deps {
				emit(d)
			}

			if v.inst < 0 {
				ci := -v.inst - 1
				if ci >= 0 && ci < len(chars) && chars[ci].c != nil && !chars[ci].done {
					if ci == 0 && heroReady {
						screen.DrawImage(g.playerFrame, &heroOp)
					} else {
						chars[ci].c.Draw(screen, g.zoom, worldToScreen)
					}

					chars[ci].done = true
				}

				return
			}

			drawInst(v.inst)
		}
		for k := range visible {
			emit(k)
		}
	}
	// Catch any characters whose Y was past every object, draw them after the
	// world.
	// Falls back to a cyan diamond if the character has no sprite layers (load
	// failure).
	for i := range chars {
		if chars[i].done || chars[i].c == nil {
			continue
		}

		if !chars[i].c.Draw(screen, g.zoom, worldToScreen) {
			px, py := worldToScreen(chars[i].c.X, chars[i].c.Y)
			size := 8.0 * g.zoom
			c := color.NRGBA{R: 0x00, G: 0xff, B: 0xff, A: 0xff}
			vector.StrokeLine(screen, float32(px), float32(py-size), float32(px+size), float32(py), 1, c, false)
			vector.StrokeLine(screen, float32(px+size), float32(py), float32(px), float32(py+size), 1, c, false)
			vector.StrokeLine(screen, float32(px), float32(py+size), float32(px-size), float32(py), 1, c, false)
			vector.StrokeLine(screen, float32(px-size), float32(py), float32(px), float32(py-size), 1, c, false)
		}
	}

	if g.showObjects {
		g.drawLightning(screen, worldToScreen)

		view := image.Rect(int(viewMinX), int(viewMinY), int(math.Ceil(viewMaxX)), int(math.Ceil(viewMaxY)))
		g.drawRoofs(screen, view, worldToScreen)

		// The hero's pixels are either opaque or transparent. Replaying the
		// same frame at half strength only changes pixels covered since the
		// sorted draw. Keep the shroud above both passes.
		if heroReady {
			heroOp.ColorScale.ScaleAlpha(128.0 / 255)
			screen.DrawImage(g.playerFrame, &heroOp)
		}
	}

	if s := g.visibleShroud(); s != nil {
		ox, oy := worldToScreen(0, 0)
		g.shroudRenderer.draw(screen, s, g.zoom, ox, oy)
	}

	// Collider debug overlay (F10): sample the walkability grid across the
	// visible world and mark every cell that blocks the player in red,
	// plus the single cell the player currently occupies in green.
	// Sampling the grid (rather than drawing collider boxes) shows exactly
	// what movement tests — door state, refcounted overlaps and all —
	// aligned with the sprites under the same orthographic projection, and
	// the green cell is the mover's whole footprint (the engine's movers
	// carry no radius and own exactly one cell).
	if g.showColliders {
		const sample = 8 // world px between probes

		red := color.NRGBA{R: 0xff, G: 0x30, B: 0x30, A: 0xa0}
		green := color.NRGBA{R: 0x30, G: 0xff, B: 0x30, A: 0xc0}

		dot := float32(2 * g.zoom)
		if dot < 1 {
			dot = 1
		}
		// The mover's occupancy cell (leg destination, or standing cell
		// when idle) is the engine's notion of "the cell the player is
		// in" — discrete and advanced per leg, so it tracks the sprite
		// without the floor()-of-live-position lead/lag.
		playerCell, playerOK := g.mover.CellIndex()

		for wy := int(viewMinY) &^ (sample - 1); wy < int(viewMaxY); wy += sample {
			for wx := int(viewMinX) &^ (sample - 1); wx < int(viewMaxX); wx += sample {
				col := red
				if cell, ok := collision.CellIndex(wx, wy); playerOK && ok && cell == playerCell {
					col = green
				} else if !g.walkGrid.Blocked(wx, wy, playerMask) {
					continue
				}

				sx, sy := worldToScreen(float64(wx), float64(wy))
				vector.FillRect(screen, float32(sx), float32(sy), dot, dot, col, false)
			}
		}
	}

	// Click-to-walk target, small green crosshair, drawn on top.
	if g.hasDest {
		dx, dy := worldToScreen(g.destX, g.destY)
		size := 5.0 * g.zoom
		c := color.NRGBA{R: 0x00, G: 0xff, B: 0x00, A: 0xff}
		vector.StrokeLine(screen, float32(dx-size), float32(dy), float32(dx+size), float32(dy), 1, c, false)
		vector.StrokeLine(screen, float32(dx), float32(dy-size), float32(dx), float32(dy+size), 1, c, false)
	}

	if g.showDebug || g.showRegions || g.showColliders {
		msg := bytes.NewBufferString("")

		follow := "follow"
		if !g.cameraFollow {
			follow = "free"
		}

		fmt.Fprintf(msg, "region %d  cam (%.0f, %.0f)  player (%.0f, %.0f) %s[F9]  zoom %.2fx  %.1f fps",
			g.region, g.camX, g.camY, g.player.X, g.player.Y, follow, g.zoom, ebiten.ActualFPS())
		fmt.Fprintf(msg, "  fog[F6]:%t", !g.hideShroud)

		if g.showColliders {
			fmt.Fprintf(msg, "  colliders[F10]")
		}

		fmt.Fprint(msg, "  regions[F11]")

		// Hover info: world (X,Y), cell (CX,CY), and the topmost object instance
		// whose rendered sprite contains the cursor.
		hoverWX, hoverWY := g.screenToWorld(mx, my)
		hoverCX := int(hoverWX) / cellPx
		hoverCY := int(hoverWY) / cellPx
		fmt.Fprintf(msg, "\nhover  world (%.0f, %.0f)  cell (%d, %d)",
			hoverWX, hoverWY, hoverCX, hoverCY)

		closest := g.hoverObjectAt(hoverWX, hoverWY)
		if closest >= 0 {
			in := g.insts[closest]
			name := ""
			sb := uint32(0)

			if g.catalog != nil && in.ObjID >= 0 && in.ObjID < len(g.catalog.Entries) {
				e := g.catalog.Entries[in.ObjID]
				name = e.Name
				sb = e.SBFlags
			}

			fmt.Fprintf(msg, "\n  obj id=%d %q  layer=%d  sb=0x%05x", in.ObjID, name, in.Layer, sb)

			if in.pickup {
				fmt.Fprint(msg, "  [pick up / I: inventory]")
			} else if in.Interactive {
				state := "closed"
				if in.Open {
					state = "open"
				}

				fmt.Fprintf(msg, "  [interactive: %s]", state)
			}
		}

		if g.showRegions {
			fmt.Fprint(msg, g.drawNamedRegions(screen, worldToScreen))
		}

		ebitenutil.DebugPrint(screen, msg.String())
	}

	if g.talk.Active() || (g.cutaway != nil && g.cutaway.playing != nil) {
		g.drawDialog(screen)
	} else if g.cutaway == nil {
		for _, label := range labels {
			if label.index == target && image.Pt(mx, my).In(label.box) {
				label.lines = g.objectTip(&g.insts[target])
				label.box.Max = label.box.Min.Add(tipSize(label.lines, label.scale))
				labelHover = true
			}

			drawTipBox(screen, label.box, label.lines, label.scale)
		}

		if g.hud != nil && !g.journal.open {
			g.drawHUD(screen)
		}

		if target >= 0 && !labelHover && g.bag.art != nil {
			in := &g.insts[target]
			g.drawObjectTip(screen, image.Pt(mx, my), g.objectTip(in), false)
		}

		if len(g.bag.plates) != 0 {
			g.drawInventory(screen)
		} else {
			g.journal.draw(screen, g.winW, g.winH)
		}
	}

	if g.healing.message != "" {
		g.drawHealing(screen)
	}

	if g.noticeTicks > 0 {
		ebitenutil.DebugPrintAt(screen, g.saveNotice, 16, 96)
	}

	if g.wantShot {
		g.wantShot = false

		path := fmt.Sprintf("screenshots/divine-%s.png", time.Now().Format("20060102-150405"))
		if err := saveScreenshot(screen, path); err != nil {
			log.Printf("screenshot: %v", err)
		} else {
			log.Printf("screenshot: %s", path)
		}
	}

	if g.shotPath != "" {
		if err := saveScreenshot(screen, g.shotPath); err != nil {
			log.Fatalf("screenshot: %v", err)
		}

		log.Printf("screenshot: %s", g.shotPath)
		os.Exit(0)
	}
}

// saveScreenshot reads the current framebuffer and writes it as PNG to path.
func saveScreenshot(screen *ebiten.Image, path string) error {
	b := screen.Bounds()
	w, h := b.Dx(), b.Dy()
	buf := make([]byte, w*h*4)
	screen.ReadPixels(buf)
	img := &image.RGBA{Pix: buf, Stride: w * 4, Rect: image.Rect(0, 0, w, h)}

	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}

	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	return png.Encode(f, img)
}
