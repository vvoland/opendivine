// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"math"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"grono.dev/opendivine/pkg/assets/gametext"
	"grono.dev/opendivine/pkg/assets/nsound"
	"grono.dev/opendivine/pkg/assets/soundcmp"
)

type hudButton struct {
	pos                        image.Point
	area                       image.Rectangle
	normal, highlight, pressed *ebiten.Image
	tip                        string
	click                      nsound.Key
}

type hud struct {
	back, panel *ebiten.Image
	buttons     [12]hudButton
	plateClicks map[int]nsound.Key
	combat      hudButton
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

var clickSound = regexp.MustCompile(`clicksound\s*\(2,\s*(\d+),\s*0,\s*(\d+)\)`)

func buttonSound(block string) nsound.Key {
	m := clickSound.FindStringSubmatch(block)
	if m == nil {
		return nsound.Key{}
	}

	object, _ := strconv.Atoi(m[1])
	event, _ := strconv.Atoi(m[2])

	return nsound.Key{Domain: nsound.UI, Object: object, Event: nsound.Event(event)}
}

// These plates share image list 8 and reuse the same normal button cells
// across forms. Only read the sound declared inside each button's block.
func loadPlateClicks(archive *soundcmp.Archive) (map[int]nsound.Key, error) {
	clicks := make(map[int]nsound.Key)
	button := regexp.MustCompile(`(?s)begin button\b(.*?)end button`)
	normal := regexp.MustCompile(`normal image list 8 index (\d+)`)

	for _, name := range []string{"dialogpl", "inventpl", "statuspl", "diary"} {
		data, err := archive.Read("bmg/" + name + ".bmg")
		if err != nil {
			return nil, err
		}

		for _, block := range button.FindAllString(string(data), -1) {
			m := normal.FindStringSubmatch(block)

			key := buttonSound(block)
			if m == nil || key.Domain != nsound.UI {
				continue
			}

			id, _ := strconv.Atoi(m[1])
			clicks[id] = key
		}
	}

	return clicks, nil
}

func (g *Game) clickPlateButton(id int) {
	if g.hud == nil || g.playSound == nil {
		return
	}

	if key, ok := g.hud.plateClicks[id]; ok {
		g.playSound(key)
	}
}

func loadHUD(dir string) (*hud, error) {
	f, err := os.Open(dir + "/dat/flat.cmp")
	if err != nil {
		return nil, err
	}
	defer f.Close()

	archive, err := soundcmp.Open(f)
	if err != nil {
		return nil, err
	}

	data, err := archive.Read("bmg/energyplate.bmg")
	if err != nil {
		return nil, err
	}

	text, err := os.ReadFile(localizationDir(dir) + "/text.cmp")
	if err != nil {
		return nil, err
	}

	labels, err := gametext.UI(text)
	if err != nil {
		return nil, err
	}

	h := new(hud)

	h.plateClicks, err = loadPlateClicks(archive)
	if err != nil {
		return nil, err
	}

	if err = h.font.load(dir + "/fonts/fontn3.fnt"); err != nil {
		return nil, err
	}

	art, err := openImagelist(dir, 8)
	if err != nil {
		return nil, err
	}

	decode := func(list, id int) (*ebiten.Image, error) {
		if list != 8 {
			return nil, fmt.Errorf("invalid HUD image list %d", list)
		}

		cell, err := art.DecodeCell(id)
		if err != nil {
			return nil, fmt.Errorf("decode image list %d cell %d: %w", list, id, err)
		}

		return ebitenImageFromObject(cell), nil
	}
	_, form, _ := strings.Cut(string(data), `name "Energy Slot Plate Slot Form"`)
	form, _, _ = strings.Cut(form, "end form")
	num := func(s string) int { v, _ := strconv.Atoi(s); return v }

	back := regexp.MustCompile(`normal image list (\d+) index (\d+)`).FindStringSubmatch(form)
	if back == nil {
		return nil, errors.New("missing HUD backdrop")
	}

	h.back, err = decode(num(back[1]), num(back[2]))
	if err != nil {
		return nil, err
	}

	h.panel = ebiten.NewImageWithOptions(h.back.Bounds(), nil)

	pos := map[int]image.Point{}
	for _, m := range regexp.MustCompile(`custom id (\d+) end custom position \((\d+),\s*(\d+)\)`).FindAllStringSubmatch(form, -1) {
		pos[num(m[1])] = image.Pt(num(m[2]), num(m[3]))
	}

	states := regexp.MustCompile(`(normal|pressed|highlight)\s+list (\d+)\s+index (\d+)`)
	tip := regexp.MustCompile(`tooltip\s+(\d+)`)
	area := regexp.MustCompile(`area\s*\((\d+),\s*(\d+)\)\s*-\s*\((\d+),\s*(\d+)\)`)

	for id, name := range hudControls {
		if name == "" {
			continue
		}

		_, block, _ := strings.Cut(string(data), `name "Energy Slot Plate `+name+` Button"`)
		block, _, _ = strings.Cut(block, "end clipbutton")
		a, t := area.FindStringSubmatch(block), tip.FindStringSubmatch(block)

		p, ok := pos[id]
		if !ok || a == nil || t == nil {
			return nil, fmt.Errorf("missing HUD control %s", name)
		}

		b := &h.buttons[id]
		b.pos, b.tip = p, labels[uint32(num(t[1]))]
		b.click = buttonSound(block)

		// The form locates the visible clip, not the top of the icon.
		clip := image.Rect(num(a[1]), num(a[2]), num(a[3]), num(a[4]))
		b.pos = p.Sub(clip.Min)
		b.area = clip.Add(b.pos)

		for _, m := range states.FindAllStringSubmatch(block, -1) {
			list, cell := num(m[2]), num(m[3])

			im, err := decode(list, cell)
			if err != nil {
				return nil, err
			}

			switch m[1] {
			case "normal":
				b.normal = im
			case "pressed":
				b.pressed = im
			case "highlight":
				b.highlight = im
			}
		}

		if b.normal == nil || b.pressed == nil || b.highlight == nil {
			return nil, fmt.Errorf("missing HUD artwork for %s", name)
		}

		if name == "Fight" {
			// The BMG only declares the dove. Combat replaces it with the bloody sword.
			h.combat = *b
			for i, state := range []**ebiten.Image{&h.combat.normal, &h.combat.highlight, &h.combat.pressed} {
				*state, err = decode(8, 415+i)
				if err != nil {
					return nil, err
				}
			}
		}
	}
	// Energy bar fills are not part of the button declarations.
	h.barLabels = [4]string{labels[656], labels[657], labels[658], labels[660]}

	for i, id := range []int{137, 138, 182, 184} {
		var ok bool

		h.positions[i], ok = pos[[]int{12, 13, 14, 16}[i]]
		if !ok {
			return nil, fmt.Errorf("missing HUD bar %d", i)
		}

		h.bars[i], err = decode(8, id)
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
		if g.playSound != nil && b.click.Domain == nsound.UI {
			g.playSound(b.click)
		}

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
			tip = b.tip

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

	if tip != "" {
		mx, my := ebiten.CursorPosition()
		w := float64(h.font.width(tip)+12) * k
		left := max(0, min(float64(mx)-w/2, float64(g.winW)-w))
		top := max(0, float64(my)-25*k)
		vector.FillRect(dst, float32(left), float32(top), float32(w), float32(20*k), color.NRGBA{0, 0, 0, 225}, false)
		h.font.leftScaled(dst, left+6*k, top+2*k, k, tip)
	}
}
