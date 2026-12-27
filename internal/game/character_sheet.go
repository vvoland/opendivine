// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	columns  = 5
	pageSize = columns * 4
)

// The equipment targets are painted into the ShieldPlate background (list 8, cell 2).
var wornBoxes = [...]image.Rectangle{
	image.Rect(81, 14, 144, 75), image.Rect(81, 78, 144, 121), image.Rect(81, 125, 144, 222),
	image.Rect(14, 14, 76, 194), image.Rect(148, 14, 210, 194),
	image.Rect(14, 198, 76, 239), image.Rect(148, 198, 210, 239),
	image.Rect(148, 243, 210, 314), image.Rect(81, 225, 144, 278),
	image.Rect(81, 282, 144, 353), image.Rect(14, 243, 76, 314),
}

type plate uint8

const (
	statusPlate plate = iota
	gearPlate
	bagPlate
)

var closeButtons = [...]image.Point{
	statusPlate: {81, 322}, gearPlate: {149, 323}, bagPlate: {135, 265},
}

// Default offsets measured at 1024×768. Keep the two lower windows
// anchored to the bottom center and equipment near the top left.
func (g *Game) platePosition(id plate) (x, y, scale float64) {
	size := g.bag.art.background[id].Bounds().Size()

	scale = min(1, float64(g.winW)/float64(size.X), float64(g.winH)/float64(size.Y))
	x, y = 100, 100

	switch id {
	case statusPlate:
		x, y = float64(g.winW/2-382), float64(g.winH-367)
	case bagPlate:
		x, y = float64(g.winW/2+60), float64(g.winH-367)
	}

	x = math.Floor(max(0, min(x, float64(g.winW)-float64(size.X)*scale)))
	y = math.Floor(max(0, min(y, float64(g.winH)-float64(size.Y)*scale)))

	return x, y, scale
}

func (g *Game) plateUnderCursor() (plate, image.Point) {
	mx, my := ebiten.CursorPosition()

	for _, id := range slices.Backward(g.bag.plates) {
		x, y, k := g.platePosition(id)

		pt := image.Pt(int(math.Floor((float64(mx)-x)/k)), int(math.Floor((float64(my)-y)/k)))
		if pt.In(g.bag.art.background[id].Bounds()) {
			return id, pt
		}
	}

	return 0, image.Pt(-1, -1)
}

func (g *Game) itemTab(class int) int {
	category := int(g.catalog.Entries[class].Class)
	if category < 1 || category > 4 {
		return 5
	}

	return category
}

func tabBox(i int) image.Rectangle {
	x := 13 + i*62
	return image.Rect(x, 13, x+58, 49)
}

func (g *Game) showTab(tab int) {
	b := &g.bag
	b.tab, b.selected = tab, 0

	b.visible = b.visible[:0]
	for _, stack := range b.stacks {
		if tab == g.itemTab(stack.class) {
			b.visible = append(b.visible, stack)
		}
	}

	b.checkLayout()
}

func (g *Game) togglePlate(p plate) {
	b := &g.bag
	if i := slices.Index(b.plates, p); i >= 0 {
		b.plates = slices.Delete(b.plates, i, i+1)
		return
	}

	if len(b.plates) == 0 {
		b.groupItems()
		g.showTab(max(1, b.tab))
	}

	b.plates = append(b.plates, p)
}

func (g *Game) openOrClosePlate(id plate) {
	b := &g.bag
	if b.art == nil {
		return
	}

	if b.panel == nil {
		b.panel = ebiten.NewImage(b.art.background[bagPlate].Bounds().Dx(), 368)
	}

	g.togglePlate(id)
}

func (g *Game) updateInventory() bool {
	b := &g.bag
	for _, key := range plateKeys {
		if g.controls.pressed(key.action) {
			g.openOrClosePlate(key.plate)
			return true
		}
	}

	if len(b.plates) == 0 {
		return false
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		b.plates = b.plates[:0]
		return true
	}

	_, wheel := ebiten.Wheel()

	previous := b.selected
	switch {
	case inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft):
		b.keyboard = false

		g.clickSheet(g.plateUnderCursor())
	case !slices.Contains(b.plates, bagPlate):
		return true
	case inpututil.IsKeyJustPressed(ebiten.KeyEnter) && len(b.visible) > 0:
		b.keyboard = true
		g.toggleEquipment(b.visible[b.selected].class)
	case inpututil.IsKeyJustPressed(ebiten.KeyRight):
		b.selected++
	case inpututil.IsKeyJustPressed(ebiten.KeyLeft):
		b.selected--
	case inpututil.IsKeyJustPressed(ebiten.KeyDown):
		b.selected += columns
	case inpututil.IsKeyJustPressed(ebiten.KeyUp):
		b.selected -= columns
	case wheel < 0 || inpututil.IsKeyJustPressed(ebiten.KeyPageDown):
		b.selected += pageSize
	case wheel > 0 || inpututil.IsKeyJustPressed(ebiten.KeyPageUp):
		b.selected -= pageSize
	}

	if previous != b.selected && !inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		b.keyboard = true
	}

	b.selected = max(0, min(b.selected, len(b.visible)-1))

	return true
}

func (g *Game) clickSheet(id plate, cursor image.Point) {
	b := &g.bag

	if cursor.X < 0 {
		return
	}

	if cursor.In(b.art.images[197].Bounds().Add(closeButtons[id])) {
		g.togglePlate(id)
		return
	}

	if d := b.pickItem(id, cursor); d != nil {
		d.start = image.Pt(ebiten.CursorPosition())
		b.drag = d

		return
	}

	if id != bagPlate {
		return
	}

	for i := range b.art.tabs {
		if cursor.In(tabBox(i)) {
			g.showTab(i + 1)

			return
		}
	}

	if cursor.In(image.Rect(296, 55, 318, 255)) {
		if cursor.Y < 155 {
			b.selected -= pageSize
		} else {
			b.selected += pageSize
		}
	}
}

func (g *Game) drawInventory(screen *ebiten.Image) {
	b := &g.bag
	a, p := b.art, b.panel
	hover, pt := g.plateUnderCursor()

	var inspect itemStack

	mx, my := ebiten.CursorPosition()
	anchor := image.Pt(mx, my)
	dragging := b.drag != nil && b.drag.moving

	for _, id := range b.plates {
		cursor := image.Pt(-1, -1)
		if hover == id {
			cursor = pt
		}

		p.Clear()
		blit(p, a.background[id], 0, 0)

		switch id {
		case statusPlate:
			g.drawStatus()
		case gearPlate:
			for i, slot := range equipSlots {
				if idx, ok := b.worn[slot]; ok && (!dragging || b.drag.slot != slot) {
					g.drawItem(wornBoxes[i], g.equipmentIcon(b.items[idx]))

					if cursor.In(wornBoxes[i]) {
						inspect = itemStack{class: b.items[idx], count: 1}
					}
				}
			}
		case bagPlate:
			if stack := g.drawBag(cursor); stack.count > 0 {
				inspect = stack
			}
		}

		g.sheetButton(197, closeButtons[id], cursor, false)

		x, y, k := g.platePosition(id)
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Scale(k, k)
		op.GeoM.Translate(x, y)
		screen.DrawImage(p, op)
	}

	if dragging {
		if im := g.bagIcon(b.drag.class); im != nil {
			_, _, scale := g.platePosition(bagPlate)
			pos := b.drag.offset.Sub(im.Bounds().Size().Div(2))
			op := &ebiten.DrawImageOptions{}
			op.GeoM.Translate(float64(pos.X), float64(pos.Y))
			op.GeoM.Scale(scale, scale)
			op.GeoM.Translate(float64(mx), float64(my))
			op.ColorScale.ScaleAlpha(0.65)
			screen.DrawImage(im, op)
		}
	} else if inspect.count > 0 {
		g.drawItemInfo(screen, anchor, inspect, b.wornSlot(inspect.class) != "")
	} else if b.keyboard && len(b.visible) > 0 && slices.Contains(b.plates, bagPlate) {
		x, y, k := g.platePosition(bagPlate)
		pos := b.itemBox(b.selected).Min
		stack := b.visible[b.selected]
		g.drawItemInfo(screen, image.Pt(int(x+float64(pos.X)*k), int(y+float64(pos.Y)*k)), stack, b.wornSlot(stack.class) != "")
	}
}

func (g *Game) sheetButton(id int, pos, cursor image.Point, selected bool) {
	a := g.bag.art
	if cursor.In(a.images[id].Bounds().Add(pos)) {
		if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
			id++
		} else {
			id += 2
		}
	} else if selected {
		id++
	}

	blit(g.bag.panel, a.images[id], pos.X, pos.Y)
}

func (g *Game) drawBag(cursor image.Point) itemStack {
	b := &g.bag
	a, p := b.art, b.panel

	for i, id := range a.tabs {
		g.sheetButton(id, tabBox(i).Min, cursor, b.tab == i+1)
	}

	g.sheetButton(209, image.Pt(297, 55), cursor, false)
	g.sheetButton(213, image.Pt(297, 229), cursor, false)

	page := b.selected / pageSize
	pages := max(1, (len(b.visible)+pageSize-1)/pageSize)
	blit(p, a.images[291], 297, 82+page*132/max(1, pages-1))

	var inspect itemStack

	first := page * pageSize
	for i, stack := range b.visible[first:min(len(b.visible), first+pageSize)] {
		if b.drag != nil && b.drag.moving && b.drag.class == stack.class {
			continue
		}

		box := b.itemBox(first + i)
		if cursor.In(box) {
			inspect = stack
		}

		if b.keyboard && first+i == b.selected {
			vector.StrokeRect(p, float32(box.Min.X), float32(box.Min.Y), 48, 44, 1, color.NRGBA{208, 173, 104, 220}, false)
		}

		g.drawItem(box, g.bagIcon(stack.class))

		if b.wornSlot(stack.class) != "" {
			vector.FillRect(p, float32(box.Min.X), float32(box.Max.Y-15), 48, 15, color.NRGBA{0, 0, 0, 190}, false)
			a.title.center(p, box.Min.X+24, box.Max.Y-14, "Worn")
		}

		if stack.count > 1 {
			a.normal.center(p, box.Max.X-10, box.Max.Y-16, strconv.Itoa(stack.count))
		}
	}

	return inspect
}

// The bag uses loose world sprites, not the HUD's framed floating icons.
func (g *Game) bagIcon(class int) *ebiten.Image {
	if spr := g.objectSprite(class); spr != nil {
		return spr.img
	}

	return nil
}

func (g *Game) equipmentIcon(class int) *ebiten.Image {
	a := g.bag.art

	eq, ok := g.bag.gear[class]
	if !ok || a.equipmentList == nil {
		return g.bagIcon(class)
	}

	id := int(eq.Image)
	if im, cached := a.icons[id]; cached {
		return im
	}

	cell, err := a.equipmentList.DecodeCell(id)
	if err != nil {
		return g.bagIcon(class)
	}

	im := ebitenImageFromObject(cell)
	a.icons[id] = im

	return im
}

func (g *Game) drawItem(box image.Rectangle, im *ebiten.Image) {
	if im == nil {
		return
	}

	w, h := float64(im.Bounds().Dx()), float64(im.Bounds().Dy())
	k := min(1, float64(box.Dx()-2)/w, float64(box.Dy()-2)/h)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(k, k)
	op.GeoM.Translate(math.Round((float64(box.Min.X+box.Max.X)-w*k)/2), math.Round((float64(box.Min.Y+box.Max.Y)-h*k)/2))
	g.bag.panel.DrawImage(im, op)
}

func (g *Game) drawStatus() {
	b := &g.bag
	a, p := b.art, b.panel
	// Pair statuspl.cmp positions with text.cmp string IDs. Only substitute
	// the numeric placeholders; the asset is not a Go format string.
	stat := func(row int, label uint32, values ...any) {
		text := a.labels[label]
		for _, v := range values {
			text = strings.Replace(text, "%d", fmt.Sprint(v), 1)
		}

		font := &a.small

		switch row {
		case 0, 3, 6, 9:
			font = &a.normal
		case 12:
			font = &a.health
		case 13:
			font = &a.magic
		case 14:
			font = &a.title
		case 16, 17, 18, 19, 21, 22:
			font = &a.gray
		}

		pt := a.stats[row]
		font.center(p, pt.X, pt.Y, text)
	}

	if s := g.player.Startup; s != nil {
		pt := a.stats[28]
		a.title.center(p, pt.X, pt.Y, s.Name)

		switch g.cfg.Class {
		case "warm", "warf":
			stat(14, 228, s.Level)
		case "wizm", "wizf":
			stat(14, 229, s.Level)
		case "surm", "surf":
			stat(14, 230, s.Level)
		}

		stat(15, 231, s.Experience)
		// Status plate threshold for L+1 (re_docs/progression.md).
		stat(20, 232, levelXP(s.Level+1))
		stat(12, 226, s.HP, s.MaxHP)
		stat(13, 227, s.Mana, s.MaxMana)
		stat(0, 222, s.Strength)
		stat(3, 223, s.Dexterity)
		stat(6, 224, s.Intelligence)
		stat(9, 225, s.MaxStamina)
		stat(16, 233, s.Offense)
		stat(17, 234, s.Defense)
		stat(23, 240, s.LightningResistance)
		stat(24, 241, s.FireResistance)
		stat(25, 242, s.PoisonResistance)
		stat(26, 243, s.SpiritResistance)
	}

	if idx, ok := b.worn["Weapon"]; ok {
		// Base weapon range, before mastery and generated modifiers.
		eq := b.gear[b.items[idx]]
		if eq.Dice > 0 && eq.Sides > 0 {
			stat(21, 235, eq.Dice+eq.Add, eq.Dice*eq.Sides+eq.Add)
		}
	}

	var weight uint64
	for _, item := range b.stacks {
		weight += uint64(item.count) * uint64(g.catalog.Entries[item.class].Weight)
	}

	if s := g.player.Startup; s != nil {
		// StatusPlate at 0x52de6c uses effective strength, not level.
		stat(18, 237, weight, (s.Strength+80)*20)
	} else {
		stat(18, 238, weight)
	}
}

func (g *Game) drawItemInfo(dst *ebiten.Image, cursor image.Point, stack itemStack, worn bool) {
	b := &g.bag
	a := b.art
	obj := g.catalog.Entries[stack.class]

	title := obj.Name
	if worn {
		title += "  (worn)"
	}

	detail := fmt.Sprintf("Weight %d", uint64(stack.count)*uint64(obj.Weight))
	requirements := ""
	font := &a.small

	if eq, ok := b.gear[stack.class]; ok {
		if eq.Hands > 0 {
			detail += fmt.Sprintf("    Damage %dd%d%+d", eq.Dice, eq.Sides, eq.Add)
		} else if eq.ArmorClass > 0 {
			detail += fmt.Sprintf("    Armor %d", eq.ArmorClass)
		}

		if !g.meetsRequirements(eq) {
			font = &a.red
		}

		requirements = fmt.Sprintf("Requires %s %d, %s %d", a.labels[218], eq.Strength, a.labels[219], eq.Dexterity)
	}

	w := max(a.normal.width(title), a.small.width(detail), font.width(requirements)) + 12

	h := 28
	if requirements != "" {
		h += 15
	}

	left := max(0, min(cursor.X+20, g.winW-w))
	y := max(0, min(cursor.Y-h, g.winH-h))
	vector.FillRect(dst, float32(left), float32(y), float32(w), float32(h), color.NRGBA{0, 0, 0, 185}, false)
	x := left + w/2
	a.normal.center(dst, x, y, title)
	a.small.center(dst, x, y+14, detail)

	if requirements != "" {
		font.center(dst, x, y+26, requirements)
	}
}
