// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"fmt"
	"image"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"grono.dev/opendivine/pkg/assets/agentclass"
	"grono.dev/opendivine/pkg/assets/apacked"
	"grono.dev/opendivine/pkg/assets/assetid"
	"grono.dev/opendivine/pkg/assets/gametext"
	"grono.dev/opendivine/pkg/assets/nsound"
)

const heroNameLimit = 16

const (
	difficultyEasy = iota
	difficultyNormal
	difficultyHard
)

type stageHero struct {
	origin     agentclass.Origin
	labelIndex uint32 // text.cmp order, independent of stage position
	figure     stageFigure
}

type stageFigure struct {
	track, frame, phase int
	backward            bool
}

type creator struct {
	menu                                  *menuScreen
	heroes                                []stageHero
	animations                            *apacked.File
	labels                                map[uint32]string
	stageArt, portraitsAndSkills, buttons map[int]*ebiten.Image
	normal, gold, blue, red               plateFont
	difficulty                            int
	slot, portrait                        int
	name                                  string
	replaceName                           bool
	ticks                                 int
	sounds                                selectionAudio
}

func newCreator(menu *menuScreen) (*creator, error) {
	dir := menu.cfg.GamedataDir

	text, err := os.ReadFile(filepath.Join(localizationDir(dir), "text.cmp"))
	if err != nil {
		return nil, err
	}

	labels, err := gametext.UI(text)
	if err != nil {
		return nil, err
	}

	c := &creator{
		menu: menu, labels: labels, slot: -1,
		name: "Hero", replaceName: true, difficulty: difficultyNormal,
	}
	for i, origin := range agentclass.Origins() {
		c.heroes = append(c.heroes, stageHero{origin: origin, labelIndex: uint32(i)})
	}

	slices.SortFunc(c.heroes, func(a, b stageHero) int { return a.origin.StageX - b.origin.StageX })

	if err := c.loadStage(dir); err != nil {
		return nil, err
	}

	if err := c.loadControls(dir); err != nil {
		return nil, err
	}

	c.sounds.load(dir)

	return c, nil
}

func (c *creator) loadStage(dir string) error {
	var portraitAndSkillIDs []int
	for _, hero := range c.heroes {
		portraitAndSkillIDs = append(portraitAndSkillIDs, hero.origin.Portraits...)
		for _, skill := range hero.origin.Skills {
			if id, ok := assetid.SkillIcons[skill]; ok {
				portraitAndSkillIDs = append(portraitAndSkillIDs, id)
			}
		}
	}

	var err error

	c.portraitsAndSkills, err = creatorImages(dir, assetid.PortraitsAndSkills, portraitAndSkillIDs...)
	if err != nil {
		return err
	}

	c.animations, err = openAnimations(dir, assetid.CharacterAnimations)
	if err != nil {
		return err
	}

	ids := []int{assetid.StageBackdrop}

	for _, hero := range c.heroes {
		for _, id := range hero.origin.Tracks {
			if _, ok := c.animations.Frame(id, 0); !ok {
				return fmt.Errorf("missing selection animation %d", id)
			}

			for j := range int(c.animations.Records[id].FrameCount) {
				f, _ := c.animations.Frame(id, j)
				ids = append(ids, int(f.ImageIndex))
			}
		}
	}

	slices.Sort(ids)

	c.stageArt, err = creatorImages(dir, assetid.CharacterStage, slices.Compact(ids)...)

	return err
}

func (c *creator) loadControls(dir string) error {
	controls := []int{assetid.NameField}

	for id := range creatorButtons {
		for state := assetid.ButtonNormal; state <= assetid.ButtonDisabled; state++ {
			controls = append(controls, id+state)
		}
	}

	var err error

	c.buttons, err = creatorImages(dir, assetid.Controls, controls...)
	if err != nil {
		return err
	}

	for font, name := range map[*plateFont]string{
		&c.gold: assetid.FontGold, &c.normal: assetid.FontNormal,
		&c.blue: assetid.FontBlue, &c.red: assetid.FontRed,
	} {
		if err := font.load(filepath.Join(dir, "fonts", name)); err != nil {
			return err
		}
	}

	return nil
}

func creatorImages(dir string, list int, ids ...int) (map[int]*ebiten.Image, error) {
	r, err := openImagelist(dir, list)
	if err != nil {
		return nil, err
	}

	images := make(map[int]*ebiten.Image)

	for _, id := range ids {
		cell, err := r.DecodeCell(id)
		if err != nil {
			return nil, fmt.Errorf("decode image list %d cell %d: %w", list, id, err)
		}

		images[id] = ebitenImageFromObject(cell)
	}

	return images, nil
}

func (*creator) Layout(w, h int) (int, int) { return 1024, 768 }

func (c *creator) stageFrame(slot int) (*ebiten.Image, image.Point) {
	hero := &c.heroes[slot]
	origin, figure := hero.origin, hero.figure
	f, _ := c.animations.Frame(origin.Tracks[figure.track], figure.frame)

	return c.stageArt[int(f.ImageIndex)], image.Pt(origin.StageX+int(f.OffsetX), origin.StageY+int(f.OffsetY))
}

func (c *creator) advanceStage(hover int) {
	for slot := range c.heroes {
		hero := &c.heroes[slot]
		figure := &hero.figure

		standing := assetid.TrackIdle
		if slot == hover {
			standing = assetid.TrackHover
		}

		selected := slot == c.slot

		switch figure.track {
		case assetid.TrackIdle, assetid.TrackHover:
			if selected {
				*figure = stageFigure{track: assetid.TrackApproach}
				continue
			}
			// Hover changes the artwork, not the breathing cycle. Some
			// highlighted tracks have one fewer frame than their idle pair.
			figure.track = standing
		case assetid.TrackSelected:
			if !selected {
				*figure = stageFigure{track: assetid.TrackReturn}
				continue
			}
		}

		trackID := hero.origin.Tracks[figure.track]
		last := int(c.animations.Records[trackID].FrameCount) - 1
		figure.frame = min(figure.frame, last)
		// Wine captures average about eight poses per second at rest and
		// twice that during a step. Keep the fractional tick between frames.
		walking := figure.track == assetid.TrackApproach || figure.track == assetid.TrackReturn

		figure.phase += 8
		if walking {
			figure.phase += 8
		}

		if figure.phase < engineTPS {
			continue
		}

		figure.phase -= engineTPS

		if walking {
			// Finish the whole authored walk, even on a rapid second click.
			if figure.frame < last {
				figure.frame++
			} else if figure.track == assetid.TrackApproach {
				*figure = stageFigure{track: assetid.TrackSelected}
			} else {
				*figure = stageFigure{track: standing}
			}

			continue
		}

		if figure.frame == 0 || figure.frame == last {
			figure.backward = figure.frame == last
		}

		if last == 0 {
			continue
		}

		if figure.backward {
			figure.frame--
		} else {
			figure.frame++
		}
	}
}

var creatorButtons = map[int]image.Point{
	assetid.CancelButton: {30, 705}, assetid.ConfirmButton: {935, 705},
	assetid.EasierButton: {409, 706}, assetid.HarderButton: {576, 706},
	assetid.PrevPortraitButton: {455, 576}, assetid.NextPortraitButton: {542, 576},
}

var nameFieldBounds = image.Rect(461, 664, 570, 687)

const (
	nameInsetX = 8
	nameInsetY = 3
	nameWidth  = 96
)

func (c *creator) hoveredSlot(cursor image.Point) int {
	hover := -1
	// The selector uses a ten-pixel margin around each figure (0x475072).
	for slot := range c.heroes {
		im, p := c.stageFrame(slot)
		if cursor.In(im.Bounds().Add(p).Inset(-10)) {
			hover = slot
		}
	}

	return hover
}

func (c *creator) clickButton(id int) {
	if c.menu.music == nil {
		return
	}

	// The selector's arrows share a class, unlike the in-game scrollbars
	// (div.exe button playback at 0x451f50).
	key := nsound.Key{Domain: nsound.UI}

	switch id {
	case assetid.ConfirmButton:
		key.Event = assetid.ConfirmEvent
	case assetid.CancelButton:
		key.Event = assetid.CancelEvent
	case assetid.PrevPortraitButton, assetid.NextPortraitButton, assetid.EasierButton, assetid.HarderButton:
		key.Object, key.Event = assetid.SelectorSoundClass, assetid.SelectorEvent
	default:
		return
	}

	c.menu.music.PlayEffect(key)
}

func (c *creator) Update() (Screen, error) {
	c.ticks++
	cursor := image.Pt(ebiten.CursorPosition())
	click := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)

	pressed := func(id int) bool {
		if !click || !cursor.In(c.buttons[id].Bounds().Add(creatorButtons[id])) || c.disabled(id) {
			return false
		}

		c.clickButton(id)

		return true
	}
	if pressed(assetid.CancelButton) || inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		c.sounds.stop()
		return c.menu, nil
	}

	old := c.slot
	hover := c.hoveredSlot(cursor)

	switch {
	case pressed(assetid.EasierButton):
		c.difficulty = max(difficultyEasy, c.difficulty-1)
	case pressed(assetid.HarderButton):
		c.difficulty = min(difficultyHard, c.difficulty+1)
	case inpututil.IsKeyJustPressed(ebiten.KeyLeft):
		c.slot = (max(0, c.slot) + len(c.heroes) - 1) % len(c.heroes)
	case inpututil.IsKeyJustPressed(ebiten.KeyRight):
		c.slot = (c.slot + 1) % len(c.heroes)
	case click && hover >= 0:
		c.slot = hover
	}

	c.advanceStage(hover)

	if c.slot < 0 {
		return nil, nil
	}

	if c.slot != old {
		c.portrait = 0
		c.sounds.play(c.heroes[c.slot].origin.Class)
	}

	n := len(c.heroes[c.slot].origin.Portraits)

	switch {
	case pressed(assetid.PrevPortraitButton) || inpututil.IsKeyJustPressed(ebiten.KeyUp):
		c.portrait = (c.portrait + n - 1) % n
	case pressed(assetid.NextPortraitButton) || inpututil.IsKeyJustPressed(ebiten.KeyDown):
		c.portrait = (c.portrait + 1) % n
	case click && cursor.In(nameFieldBounds.Inset(1)):
		c.replaceName = true
	}

	c.updateName()

	if !pressed(assetid.ConfirmButton) && !inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
		return nil, nil
	}

	if strings.TrimSpace(c.name) == "" {
		return nil, nil
	}

	c.sounds.stop()

	return c.startGame()
}

func (c *creator) updateName() {
	if inpututil.IsKeyJustPressed(ebiten.KeyBackspace) && len(c.name) > 0 {
		c.name = c.name[:len(c.name)-1]
		c.replaceName = false
	}

	for _, ch := range ebiten.AppendInputChars(nil) {
		if ch < ' ' || ch > 126 || ch != ' ' && c.normal.images[ch] == nil {
			continue
		}

		if c.replaceName {
			c.name = ""
			c.replaceName = false
		}

		if len(c.name) < heroNameLimit && c.gold.width(c.name+string(ch)) < nameWidth {
			c.name += string(ch)
		}
	}
}

func (c *creator) selection() Config {
	origin := c.heroes[c.slot].origin
	cfg := c.menu.cfg
	cfg.Class = origin.Class
	cfg.HeroName = strings.TrimSpace(c.name)
	cfg.Portrait = origin.Portraits[c.portrait]
	cfg.Difficulty = c.difficulty

	return cfg
}

func (c *creator) Draw(dst *ebiten.Image) {
	blit(dst, c.stageArt[assetid.StageBackdrop], 0, 0)

	for slot := range c.heroes {
		if slot == c.slot {
			continue
		}

		im, p := c.stageFrame(slot)
		blit(dst, im, p.X, p.Y)
	}

	c.drawControls(dst)

	if c.slot < 0 {
		return
	}

	im, p := c.stageFrame(c.slot)
	blit(dst, im, p.X, p.Y)

	hero := &c.heroes[c.slot]
	c.drawBiography(dst, hero.labelIndex)
	blit(dst, c.portraitsAndSkills[hero.origin.Portraits[c.portrait]], 483, 570)
	c.drawName(dst)
	c.drawAttributes(dst, hero.origin.Stats)

	for j, skill := range hero.origin.Skills {
		if id, ok := assetid.SkillIcons[skill]; ok {
			blit(dst, c.portraitsAndSkills[id], 929, 563+72*j)
		}
	}
}

func (c *creator) disabled(id int) bool {
	return id == assetid.ConfirmButton && (c.slot < 0 || strings.TrimSpace(c.name) == "") ||
		id == assetid.EasierButton && c.difficulty == difficultyEasy ||
		id == assetid.HarderButton && c.difficulty == difficultyHard
}

func (c *creator) drawControls(dst *ebiten.Image) {
	cursor := image.Pt(ebiten.CursorPosition())

	for id, p := range creatorButtons {
		if c.slot < 0 && (id == assetid.PrevPortraitButton || id == assetid.NextPortraitButton) {
			continue
		}

		switch {
		case c.disabled(id):
			id += assetid.ButtonDisabled
		case cursor.In(c.buttons[id].Bounds().Add(p)):
			// Only Start stores the hover sprite before the pressed sprite.
			hover, pressed := assetid.ButtonHovered, assetid.ButtonPressed
			if id != assetid.ConfirmButton {
				hover, pressed = pressed, hover
			}

			if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
				id += pressed
			} else {
				id += hover
			}
		}

		blit(dst, c.buttons[id], p.X, p.Y)
	}

	c.gold.left(dst, 467, 713, c.labels[assetid.DifficultyLabel+uint32(c.difficulty)])

}

func (c *creator) drawBiography(dst *ebiten.Image, labelIndex uint32) {
	c.blue.left(dst, 45, 562, c.labels[assetid.ClassLabel+labelIndex])

	line, y := "", 586
	for word := range strings.FieldsSeq(c.labels[assetid.BiographyLabel+labelIndex]) {
		if c.normal.width(line+" "+word) > 335 {
			c.normal.left(dst, 45, y, line)
			y += 13
			line = ""
		}

		line = strings.TrimSpace(line + " " + word)
	}

	c.normal.left(dst, 45, y, line)
}

func (c *creator) drawName(dst *ebiten.Image) {
	p := nameFieldBounds.Min
	blit(dst, c.buttons[assetid.NameField], p.X, p.Y)

	name := c.name
	if !c.replaceName && c.ticks%40 < 20 {
		name += "_"
	}

	c.gold.left(dst, p.X+nameInsetX, p.Y+nameInsetY, name)
}

func (c *creator) drawAttributes(dst *ebiten.Image, stats agentclass.HeroStats) {
	// Rows follow the attribute labels in text.cmp.
	rows := []struct {
		value, y int
		font     *plateFont
	}{
		{stats.HP, 558, &c.red},
		{stats.Mana, 578, &c.blue},
		{stats.Strength, 608, &c.normal},
		{stats.Dexterity, 628, &c.normal},
		{stats.Intelligence, 648, &c.normal},
		{stats.MaxStamina, 668, &c.normal},
	}
	for i, row := range rows {
		row.font.left(dst, 659, row.y, c.labels[assetid.AttributeLabel+uint32(i)])
		row.font.left(dst, 867, row.y, strconv.Itoa(row.value))
	}
}
