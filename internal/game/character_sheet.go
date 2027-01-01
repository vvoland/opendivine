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
	"grono.dev/opendivine/pkg/assets/assetid"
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
	containerPlate
)

// Default offsets measured at 1024×768. Keep the two lower windows
// anchored to the bottom center and equipment near the top left.
func (g *Game) platePosition(id plate) (x, y, scale float64) {
	size := g.bag.art.background[id].Bounds().Size()

	scale = uiScale(g.winW, g.winH)
	x, y = 100*scale, 100*scale

	switch id {
	case statusPlate:
		x, y = float64(g.winW/2)-382*scale, float64(g.winH)-367*scale
	case bagPlate:
		x, y = float64(g.winW/2)+60*scale, float64(g.winH)-367*scale
	}

	x = math.Floor(max(0, min(x, float64(g.winW)-float64(size.X)*scale)))
	y = math.Floor(max(0, min(y, float64(g.winH)-float64(size.Y)*scale)))

	return x, y, scale
}

func (g *Game) plateUnderCursor() (plate, image.Point) {
	return g.plateAt(ebiten.CursorPosition())
}

func (g *Game) plateAt(mx, my int) (plate, image.Point) {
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
		b.groupItems(g.catalog)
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

func (b *inventory) scrollBar() scrollBar {
	pages := max(1, (len(b.visible)+pageSize-1)/pageSize)
	return b.art.bagScroll.bar(pages, 1, b.selected/pageSize)
}

func (g *Game) updateInventory() bool {
	b := &g.bag
	if b.scrollDrag.active {
		if !ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) || !ebiten.IsFocused() || !slices.Contains(b.plates, bagPlate) {
			b.scrollDrag.active = false
			return true
		}

		x, y, scale := g.platePosition(bagPlate)

		var placement ebiten.GeoM
		placement.Scale(scale, scale)
		placement.Translate(x, y)
		cursor := plateCursor(placement)
		b.selected = pageSize * b.scrollBar().position(cursor.Y-b.scrollDrag.offset)

		return true
	}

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
		g.closeContainer()

		b.plates = b.plates[:0]

		return true
	}

	_, wheel := ebiten.Wheel()
	id, cursor := g.plateUnderCursor()
	overPanel := cursor.X >= 0

	previous := b.selected
	switch {
	case overPanel && inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft):
		b.keyboard = false

		g.clickSheet(id, cursor)
	case !slices.Contains(b.plates, bagPlate):
		return overPanel
	case inpututil.IsKeyJustPressed(ebiten.KeyEnter) && len(b.visible) > 0:
		b.keyboard = true
		g.equipItem(b.visible[b.selected].index, true)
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

	return overPanel || wheel != 0
}

func (g *Game) clickSheet(id plate, cursor image.Point) {
	b := &g.bag

	if closeButton := b.art.close[id]; cursor.In(closeButton.area) {
		g.clickPlateButton(closeButton)

		if id == containerPlate {
			g.closeContainer()
		} else {
			g.togglePlate(id)
		}

		return
	}

	if id == containerPlate {
		g.takeFromContainer(cursor)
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

	for i, tab := range b.art.tabs {
		if cursor.In(tab.area) {
			g.clickPlateButton(tab)
			g.showTab(i + 1)

			return
		}
	}

	bar := b.scrollBar()
	switch {
	case cursor.In(bar.up.area):
		g.clickPlateButton(bar.up)

		b.selected -= pageSize
	case cursor.In(bar.down.area):
		g.clickPlateButton(bar.down)

		b.selected += pageSize
	case cursor.In(bar.track) && !b.scrollDrag.start(bar, cursor):
		if cursor.Y < bar.thumb.Min.Y {
			b.selected -= pageSize
		} else if cursor.Y >= bar.thumb.Max.Y {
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
						inspect = itemStack{class: b.items[idx], index: idx, count: 1}
					}
				}
			}
		case bagPlate:
			if stack := g.drawBag(cursor); stack.count > 0 {
				inspect = stack
			}
		case containerPlate:
			if stack := g.drawContainer(cursor); stack.count > 0 {
				inspect = stack
			}
		}

		a.close[id].draw(p, cursor, false)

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
	} else if inspect.count > 0 && hover == containerPlate {
		g.drawObjectTip(screen, anchor, g.itemTip(&objectInst{ObjID: inspect.class}, nil, inspect.count, true), true)
	} else if inspect.count > 0 {
		g.drawObjectTip(screen, anchor, g.carriedTip(inspect), true)
	} else if b.keyboard && len(b.visible) > 0 && slices.Contains(b.plates, bagPlate) {
		x, y, k := g.platePosition(bagPlate)
		pos := b.itemBox(b.selected).Min
		stack := b.visible[b.selected]
		g.drawObjectTip(screen, image.Pt(int(x+float64(pos.X)*k), int(y+float64(pos.Y)*k)), g.carriedTip(stack), true)
	}
}

func (g *Game) drawBag(cursor image.Point) itemStack {
	b := &g.bag
	a, p := b.art, b.panel

	for i, tab := range a.tabs {
		tab.draw(p, cursor, b.tab == i+1)
	}

	page := b.selected / pageSize
	b.scrollBar().draw(p, cursor, b.scrollDrag.active)

	var inspect itemStack

	first := page * pageSize
	for i, stack := range b.visible[first:min(len(b.visible), first+pageSize)] {
		if b.drag != nil && b.drag.moving && b.drag.index == stack.index {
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
			stat(14, assetid.WarriorLevelLabel, s.Level)
		case "wizm", "wizf":
			stat(14, assetid.MageLevelLabel, s.Level)
		case "surm", "surf":
			stat(14, assetid.SurvivorLevelLabel, s.Level)
		}

		stat(15, assetid.ExperienceLabel, s.Experience)
		// Status plate threshold for L+1 (re_docs/progression.md).
		stat(20, assetid.NextLevelLabel, levelXP(s.Level+1))
		stat(12, assetid.VitalityLabel, s.HP, s.MaxHP)
		stat(13, assetid.MagicLabel, s.Mana, s.MaxMana)
		stat(0, assetid.StrengthLabel, s.Strength)
		stat(3, assetid.AgilityLabel, s.Dexterity)
		stat(6, assetid.IntelligenceLabel, s.Intelligence)
		stat(9, assetid.ConstitutionLabel, s.MaxStamina)
		stat(16, assetid.OffenseLabel, s.Offense)
		stat(17, assetid.DefenseLabel, s.Defense)
		stat(23, assetid.LightningResistanceLabel, s.LightningResistance)
		stat(24, assetid.FireResistanceLabel, s.FireResistance)
		stat(25, assetid.PoisonResistanceLabel, s.PoisonResistance)
		stat(26, assetid.SpiritResistanceLabel, s.SpiritResistance)
	}

	if idx, ok := b.worn["Weapon"]; ok {
		// Base weapon range, before mastery and generated modifiers.
		eq := b.gear[b.items[idx]]
		if eq.Dice > 0 && eq.Sides > 0 {
			stat(21, assetid.DamageLabel, eq.Dice+eq.Add, eq.Dice*eq.Sides+eq.Add)
		}
	}

	var weight uint64
	for _, item := range b.stacks {
		weight += uint64(item.count) * uint64(g.catalog.Entries[item.class].Weight)
	}

	if s := g.player.Startup; s != nil {
		// StatusPlate at 0x52de6c uses effective strength, not level.
		stat(18, assetid.WeightLimitLabel, weight, (s.Strength+80)*20)
	} else {
		stat(18, assetid.WeightLabel, weight)
	}
}
