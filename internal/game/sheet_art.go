// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"encoding/binary"
	"errors"
	"image"
	"os"

	"github.com/hajimehoshi/ebiten/v2"

	"grono.dev/opendivine/pkg/assets/assetid"
	"grono.dev/opendivine/pkg/assets/bmg"
	"grono.dev/opendivine/pkg/assets/cpacked"
	"grono.dev/opendivine/pkg/assets/gametext"
)

func (f *plateFont) center(dst *ebiten.Image, x, y int, text string) {
	f.left(dst, x-f.width(text)/2, y, text)
}

type sheetArt struct {
	yellow                            plateFont
	gold, normal, red                 plateFont
	small, title, gray, health, magic plateFont
	close                             [4]plateButton
	bagScroll, containerScroll        scrollControl
	stats                             [30]image.Point
	labels                            map[uint32]string
	objectNames, equipmentNames       map[uint32]string
	background                        [4]*ebiten.Image
	tabs                              []plateButton
	icons                             map[int]*ebiten.Image
	equipmentList                     *cpacked.Reader
}

func (a *sheetArt) load(dir string, ui *plateAssets) error {
	forms := ui.forms["inventpl"]

	bag, container := forms["NPC Inventory Plate"], forms["Object Inventory Plate"]
	for i, form := range []*bmg.Control{ui.forms["statuspl"]["StatusPlate Close Button"], ui.forms["shieldpl"][""], bag, container} {
		closeButton, err := ui.button(form.Child("button", 99))
		if err != nil {
			return err
		}

		a.close[i] = closeButton
	}

	if err := a.bagScroll.load(ui, forms["NPC Inventory Items"]); err != nil {
		return err
	}

	if err := a.containerScroll.load(ui, forms["Object Inventory Items"]); err != nil {
		return err
	}

	tab := bag.Child("tab", -1)

	list := tab.Child("list", -1)
	if list == nil || list.XSpacing <= 0 || list.YSpacing <= 0 {
		return errors.New("missing inventory tabs")
	}

	pos := tab.Pos.Add(list.Pos)
	for _, c := range list.Children {
		b, err := ui.button(c)
		if err != nil {
			return err
		}

		b.pos = pos
		b.area = image.Rect(0, 0, list.XSpacing, list.YSpacing).Add(pos)
		a.tabs = append(a.tabs, b)
		pos.X += list.XSpacing + list.InterX
	}

	if len(a.tabs) != 5 {
		return errors.New("missing inventory categories")
	}

	text, err := os.ReadFile(localizationDir(dir) + "/text.cmp")
	if err != nil {
		return err
	}

	a.labels, err = gametext.UI(text)
	if err != nil {
		return err
	}

	a.objectNames, _ = gametext.ObjectNames(text)
	a.equipmentNames, _ = gametext.EquipmentNames(text)

	positions, err := os.ReadFile(dir + "/dat/statuspl.cmp")
	if err != nil {
		return err
	}

	if len(positions) != 12*len(a.stats) {
		return errors.New("invalid status plate positions")
	}

	for i := range a.stats {
		row := positions[i*12:]
		a.stats[i] = image.Pt(int(binary.LittleEndian.Uint32(row)), int(binary.LittleEndian.Uint32(row[4:])))
	}

	for font, name := range map[*plateFont]string{
		&a.yellow: "fontyel3",
		&a.gold:   "fontgo2", &a.normal: "fontn2", &a.red: "fontred2",
		&a.small: "fontn3", &a.title: "fontgo3", &a.gray: "fontgra3",
		&a.health: "fontred3", &a.magic: "fontb3",
	} {
		if err := font.load(dir + "/fonts/" + name + ".fnt"); err != nil {
			return err
		}
	}

	for id, form := range map[plate]*bmg.Control{bagPlate: bag, containerPlate: container} {
		back, err := ui.button(form.Child("button", -1))
		if err != nil {
			return err
		}

		a.background[id] = back.normal
	}
	// The status and equipment backgrounds are not form buttons.
	for id, index := range map[plate]int{statusPlate: assetid.StatusBackdrop, gearPlate: assetid.EquipmentBackdrop} {
		a.background[id], err = ui.image(bmg.Cell{List: assetid.Controls, Index: index})
		if err != nil {
			return err
		}
	}

	a.icons = make(map[int]*ebiten.Image)

	a.equipmentList, err = openImagelist(dir, assetid.Equipment)

	return err
}
