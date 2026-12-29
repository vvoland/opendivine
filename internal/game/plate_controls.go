// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"errors"
	"fmt"
	"image"
	"os"

	"github.com/hajimehoshi/ebiten/v2"
	"grono.dev/opendivine/pkg/assets/bmg"
	"grono.dev/opendivine/pkg/assets/cpacked"
	"grono.dev/opendivine/pkg/assets/nsound"
	"grono.dev/opendivine/pkg/assets/soundcmp"
)

// Cache artwork only. Different buttons can share a cell without sharing
// a tooltip, a click sound or even the same pressed state.
type plateAssets struct {
	dir   string
	lists map[int]*cpacked.Reader
	cells map[bmg.Cell]*ebiten.Image
	forms map[string]map[string]*bmg.Control
}

func loadPlateAssets(dir string) (*plateAssets, error) {
	f, err := os.Open(dir + "/dat/flat.cmp")
	if err != nil {
		return nil, err
	}
	defer f.Close()

	archive, err := soundcmp.Open(f)
	if err != nil {
		return nil, err
	}

	a := &plateAssets{dir: dir, lists: make(map[int]*cpacked.Reader), cells: make(map[bmg.Cell]*ebiten.Image), forms: make(map[string]map[string]*bmg.Control)}

	for _, name := range []string{"dialogpl", "diary", "inventpl", "shieldpl", "statuspl", "energyplate"} {
		data, err := archive.Read("bmg/" + name + ".bmg")
		if err != nil {
			return nil, err
		}

		a.forms[name], err = bmg.Decode(data)
		if err != nil {
			return nil, fmt.Errorf("%s.bmg: %w", name, err)
		}
	}

	return a, nil
}

func (a *plateAssets) image(ref bmg.Cell) (*ebiten.Image, error) {
	if im := a.cells[ref]; im != nil {
		return im, nil
	}

	list := a.lists[ref.List]
	if list == nil {
		var err error

		list, err = openImagelist(a.dir, ref.List)
		if err != nil {
			return nil, err
		}

		a.lists[ref.List] = list
	}

	cell, err := list.DecodeCell(ref.Index)
	if err != nil {
		return nil, fmt.Errorf("decode image list %d cell %d: %w", ref.List, ref.Index, err)
	}

	im := ebitenImageFromObject(cell)
	a.cells[ref] = im

	return im, nil
}

type plateButton struct {
	pos                                  image.Point
	area                                 image.Rectangle
	normal, highlight, pressed, disabled *ebiten.Image
	tip                                  uint32
	click                                nsound.Key
}

func (a *plateAssets) button(c *bmg.Control) (plateButton, error) {
	if c == nil || c.Normal == (bmg.Cell{}) {
		return plateButton{}, errors.New("missing plate button or normal artwork")
	}

	b := plateButton{pos: c.Pos, tip: c.Tooltip, click: c.Click}
	for _, state := range []struct {
		ref bmg.Cell
		dst **ebiten.Image
	}{{c.Normal, &b.normal}, {c.Highlight, &b.highlight}, {c.Pressed, &b.pressed}, {c.Disabled, &b.disabled}} {
		if state.ref == (bmg.Cell{}) {
			continue
		}

		im, err := a.image(state.ref)
		if err != nil {
			return plateButton{}, err
		}

		*state.dst = im
	}

	if c.ID >= 0 || c.Kind == "clipbutton" || c.Click.Domain == nsound.UI || c.Pressed != c.Highlight {
		if b.pressed == nil || b.highlight == nil {
			return plateButton{}, fmt.Errorf("incomplete button states for %v", c.Normal)
		}
	}

	b.area = b.normal.Bounds().Add(b.pos)

	return b, nil
}

func (b plateButton) sprite(hover, pressed bool) *ebiten.Image {
	if pressed && b.pressed != nil {
		return b.pressed
	}

	if hover && b.highlight != nil {
		return b.highlight
	}

	return b.normal
}

func (b plateButton) draw(dst *ebiten.Image, mouse image.Point, selected bool) {
	hover := mouse.In(b.area)
	im := b.sprite(hover, selected || hover && ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft))
	blit(dst, im, b.pos.X, b.pos.Y)
}

func (g *Game) clickPlateButton(b plateButton) {
	if g.playSound != nil && b.click.Domain == nsound.UI {
		g.playSound(b.click)
	}
}
