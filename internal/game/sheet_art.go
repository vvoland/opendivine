// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"os"
	"regexp"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"

	"grono.dev/opendivine/pkg/assets/cpacked"
	"grono.dev/opendivine/pkg/assets/gametext"
	"grono.dev/opendivine/pkg/assets/soundcmp"
)

func (f *plateFont) center(dst *ebiten.Image, x, y int, text string) {
	f.left(dst, x-f.width(text)/2, y, text)
}

type sheetArt struct {
	yellow                            plateFont
	gold, normal, red                 plateFont
	small, title, gray, health, magic plateFont
	images                            map[int]*ebiten.Image
	stats                             [30]image.Point
	labels                            map[uint32]string
	objectNames, equipmentNames       map[uint32]string
	background                        [4]*ebiten.Image
	tabs                              [5]int
	icons                             map[int]*ebiten.Image
	equipmentList                     *cpacked.Reader
}

func (a *sheetArt) load(dir string) error {
	flat, err := os.Open(dir + "/dat/flat.cmp")
	if err != nil {
		return err
	}
	defer flat.Close()

	archive, err := soundcmp.Open(flat)
	if err != nil {
		return err
	}

	layout, err := archive.Read("bmg/inventpl.bmg")
	if err != nil {
		return err
	}

	buttons := regexp.MustCompile(`normal\s+image list 8 index (\d+)`).FindAllSubmatch(layout, 6)
	if len(buttons) != 6 {
		return errors.New("missing inventory controls")
	}

	inventory, _ := strconv.Atoi(string(buttons[0][1]))

	form := regexp.MustCompile(`(?s)name "Object Inventory Plate".*?normal\s+image list 8 index (\d+)`).FindSubmatch(layout)
	if form == nil {
		return errors.New("missing object inventory plate")
	}

	container, _ := strconv.Atoi(string(form[1]))
	for i := range a.tabs {
		a.tabs[i], _ = strconv.Atoi(string(buttons[i+1][1]))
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

	r, err := openImagelist(dir, 8)
	if err != nil {
		return err
	}

	a.images = make(map[int]*ebiten.Image)

	ids := []int{2, 186, 291, inventory, container}
	for _, id := range append(a.tabs[:], 197, 209, 213) {
		ids = append(ids, id, id+1, id+2)
	}

	for _, id := range ids {
		cell, err := r.DecodeCell(id)
		if err != nil {
			return fmt.Errorf("decode image list 8 cell %d: %w", id, err)
		}

		a.images[id] = ebitenImageFromObject(cell)
	}

	a.background = [4]*ebiten.Image{statusPlate: a.images[186], gearPlate: a.images[2], bagPlate: a.images[inventory], containerPlate: a.images[container]}
	a.icons = make(map[int]*ebiten.Image)

	a.equipmentList, err = openImagelist(dir, 5)

	return err
}
