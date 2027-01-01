// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"fmt"
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"grono.dev/opendivine/pkg/assets/assetid"
	"grono.dev/opendivine/pkg/assets/bmg"
)

type hud struct {
	back, panel *ebiten.Image
	buttons     [12]plateButton
	labels      map[uint32]string
	combat      plateButton
	bars        [4]*ebiten.Image
	barLabels   [4]string
	positions   [4]image.Point
	font        plateFont
	paused      bool
}

// The custom IDs belong to the full-size form, not the order of the
// clipbutton declarations. Inventory is the equipment button in this BMG.
// Leave unsupported slots blank on the original backdrop.
var hudControls = [...]string{
	0: "Inventory", 1: "Chest", 2: "Statistics",
	8: "Pause", 10: "Diary", 11: "Fight",
}

func loadHUD(ui *plateAssets, labels map[uint32]string) (*hud, error) {
	h := &hud{labels: labels}
	if err := h.font.load(ui.dir + "/fonts/fontn3.fnt"); err != nil {
		return nil, err
	}

	forms := ui.forms["energyplate"]
	form := forms["Energy Slot Plate Slot Form"]

	back, err := ui.button(form.Child("button", -1))
	if err != nil {
		return nil, err
	}

	h.back = back.normal
	h.panel = ebiten.NewImageWithOptions(h.back.Bounds(), nil)

	for id, name := range hudControls {
		if name == "" {
			continue
		}

		slot := form.Child("custom", id)

		c := forms["Energy Slot Plate "+name+" Button"]
		if slot == nil || c == nil || c.Area.Empty() || c.Tooltip == 0 {
			return nil, fmt.Errorf("missing HUD control %s", name)
		}

		b, err := ui.button(c)
		if err != nil {
			return nil, err
		}
		// The slot locates the clip, not the top of the icon.
		b.pos = slot.Pos.Sub(c.Area.Min)
		b.area = c.Area.Add(b.pos)

		h.buttons[id] = b
		if name == "Fight" {
			// Only the dove is declared in the BMG.
			h.combat = b
			for i, state := range []**ebiten.Image{&h.combat.normal, &h.combat.highlight, &h.combat.pressed} {
				*state, err = ui.image(bmg.Cell{List: assetid.Controls, Index: assetid.CombatButton + i})
				if err != nil {
					return nil, err
				}
			}
		}
	}
	// Energy bar fills are not part of the button declarations.
	for i, bar := range [...]struct {
		slot  int
		label uint32
		fill  int
	}{
		{12, assetid.HealthBarLabel, assetid.HealthFill},
		{13, assetid.ManaBarLabel, assetid.ManaFill},
		{14, assetid.ExperienceBarLabel, assetid.ExperienceFill},
		{16, assetid.StaminaBarLabel, assetid.StaminaFill},
	} {
		slot := form.Child("custom", bar.slot)
		if slot == nil {
			return nil, fmt.Errorf("missing HUD bar %d", i)
		}

		h.barLabels[i] = labels[bar.label]
		h.positions[i] = slot.Pos

		h.bars[i], err = ui.image(bmg.Cell{List: assetid.Controls, Index: bar.fill})
		if err != nil {
			return nil, err
		}
	}

	return h, nil
}

func (g *Game) hudPosition(mx, my int) (x, y, k float64, cursor image.Point) {
	size := g.hud.back.Bounds().Size()
	k = uiScale(g.winW, g.winH)
	x = math.Floor((float64(g.winW) - float64(size.X)*k) / 2)
	y = math.Floor(float64(g.winH) - float64(size.Y)*k)

	return x, y, k, image.Pt(int(math.Floor((float64(mx)-x)/k)), int(math.Floor((float64(my)-y)/k)))
}

func (g *Game) updateHUD() bool {
	if g.controls.pressed(combatKey) {
		g.setCombat(!g.player.Combat)
		return true
	}

	h := g.hud
	if h == nil {
		return false
	}

	if g.controls.pressed(pauseKey) {
		h.paused = !h.paused
		return true
	}

	if !inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		return false
	}

	_, _, _, pt := g.hudPosition(ebiten.CursorPosition())
	if !pt.In(h.back.Bounds()) {
		return false
	}

	if _, p := g.plateUnderCursor(); p.X >= 0 {
		return false
	}

	for i, b := range h.buttons {
		if !pt.In(b.area) {
			continue
		}

		// div.exe 0x45b701: the button plays its click, not the hotkey.
		g.clickPlateButton(b)

		switch hudControls[i] {
		case "Chest", "Statistics", "Inventory":
			g.journal.open = false
			g.openOrClosePlate([...]plate{gearPlate, bagPlate, statusPlate}[i])
		case "Diary":
			if g.journal.panel == nil {
				return true
			}

			g.closeContainer()
			g.bag.plates = nil
			g.journal.open = !g.journal.open
			g.journal.unread = false
		case "Pause":
			h.paused = !h.paused
		case "Fight":
			g.setCombat(!g.player.Combat)
		}

		return true
	}

	return true
}

func levelXP(level int) int64 {
	l := int64(level)
	return 1000 * (l*l - 1) * l / 3
}

func (g *Game) hudValues() [4][2]int64 {
	s := g.player.Startup
	base := levelXP(s.Level)
	// 0x42b106: the HUD uses the full pool, not the rounded CStats value.
	capacity := s.MaxStamina * staminaUnit

	return [4][2]int64{
		{int64(s.HP), int64(s.MaxHP)},
		{int64(s.Mana), int64(s.MaxMana)},
		{int64(s.Experience) - base, levelXP(s.Level+1) - base},
		{int64(capacity - g.staminaSpent), int64(capacity)},
	}
}

func (g *Game) drawHUD(dst *ebiten.Image) {
	h := g.hud

	x, y, k, pt := g.hudPosition(ebiten.CursorPosition())
	if _, p := g.plateUnderCursor(); p.X >= 0 {
		pt = image.Pt(-1, -1)
	}

	h.panel.Clear()
	blit(h.panel, h.back, 0, 0)

	var tip string

	for i, b := range h.buttons {
		if hudControls[i] == "" {
			continue
		}

		if hudControls[i] == "Fight" && g.player.Combat {
			b = h.combat
		}

		im := b.normal
		if pt.In(b.area) {
			tip = h.labels[b.tip]

			im = b.highlight
			if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
				im = b.pressed
			}
		} else if hudControls[i] == "Pause" && h.paused {
			im = b.pressed
		}

		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(float64(b.pos.X), float64(b.pos.Y))
		h.panel.SubImage(b.area).(*ebiten.Image).DrawImage(im, op)
	}

	if g.player.Startup != nil {
		for i, v := range g.hudValues() {
			bar, p := h.bars[i], h.positions[i]

			r := bar.Bounds()
			if pt.In(r.Add(p)) {
				tip = fmt.Sprintf("%s %d/%d", h.barLabels[i], v[0], v[1])
			}

			if v[0] <= 0 || v[1] <= 0 {
				continue
			}

			r.Max.X = int(int64(r.Dx()) * min(v[0], v[1]) / v[1])
			if !r.Empty() {
				blit(h.panel, bar.SubImage(r).(*ebiten.Image), p.X, p.Y)
			}
		}
	}

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(k, k)
	op.GeoM.Translate(x, y)
	dst.DrawImage(h.panel, op)

	if h.paused {
		const paused = "Game paused"
		h.font.leftScaled(dst, float64(g.winW)-float64(60+h.font.width(paused)/2)*k, 5*k, k, paused)
	}

	g.drawUITip(dst, tip)
}

func (g *Game) drawUITip(dst *ebiten.Image, tip string) {
	if tip == "" {
		return
	}

	k := uiScale(g.winW, g.winH)
	f := &g.hud.font
	mx, my := ebiten.CursorPosition()
	w := float64(f.width(tip)+12) * k
	left := max(0, min(float64(mx)-w/2, float64(g.winW)-w))
	top := max(0, float64(my)-25*k)
	vector.FillRect(dst, float32(left), float32(top), float32(w), float32(20*k), color.NRGBA{0, 0, 0, 225}, false)
	f.leftScaled(dst, left+6*k, top+2*k, k, tip)
}
