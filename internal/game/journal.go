// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"fmt"
	"image"
	"log"
	"os"
	"path/filepath"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"grono.dev/opendivine/internal/game/osiris"
	"grono.dev/opendivine/pkg/assets/soundcmp"
	"grono.dev/opendivine/pkg/assets/story"
)

type journal struct {
	keys                 controls
	quests               map[uint32]story.Quest
	status               map[uint32]uint32
	entries              []uint32
	page                 int
	latest               int
	hideCompleted        bool
	open, unread         bool
	panel, paper         *ebiten.Image
	buttons              map[int]*ebiten.Image
	heading, ink, notice plateFont
	scroll               int
}

func (g *Game) loadJournal(dir string) error {
	f, err := os.Open(filepath.Join(dir, "dat", "global.cmp"))
	if err != nil {
		return err
	}
	defer f.Close()

	archive, err := soundcmp.Open(f)
	if err != nil {
		return err
	}

	data, err := archive.Read("dat/" + filepath.Base(localizationDir(dir)) + "/diary_quests.txt")
	if err != nil {
		return err
	}

	quests, err := story.DecodeQuests(data)
	if err != nil {
		return err
	}

	g.journal = journal{keys: g.controls, quests: quests, status: make(map[uint32]uint32)}
	if err := g.bindQuestEvents(); err != nil {
		g.journal = journal{}
		return err
	}

	return g.journal.loadArt(dir)
}

func (j *journal) loadArt(dir string) error {
	// DiaryMainPlate640 in diary.bmg uses the parchment in list 12.
	pages, err := creatorImages(dir, 12, 2)
	if err != nil {
		return err
	}

	j.paper = pages[2]

	j.buttons, err = creatorImages(dir, 8, 352, 353, 354, 635, 636, 637, 643, 644, 645)
	if err != nil {
		return err
	}

	for font, name := range map[*plateFont]string{&j.heading: "diary_head_640", &j.ink: "fontblack2", &j.notice: "fontgo2"} {
		if err := font.load(dir + "/fonts/" + name + ".fnt"); err != nil {
			return err
		}
	}

	j.panel = ebiten.NewImageWithOptions(j.paper.Bounds(), nil)

	return nil
}

// Match transient (dialogue event, value) changes against the story's
// DialogEvent_QuestData(quest, event, value, status) facts.
func (g *Game) bindQuestEvents() error {
	facts, err := osiris.NewMemory(4)
	if err != nil {
		return err
	}

	for _, rule := range g.talk.bindings.Quests {
		row := make(osiris.Tuple, 4)

		for i, v := range [...]uint32{rule.Quest, rule.Event, rule.Value, rule.Status} {
			kind := osiris.TypeInteger
			if i == 1 {
				kind = osiris.TypeDialogEvent
			}

			row[i], err = osiris.NewValue(kind, v)
			if err != nil {
				return err
			}
		}

		if _, err := facts.Insert(row); err != nil {
			return err
		}
	}

	changes, err := osiris.NewMemory(2)
	if err != nil {
		return err
	}

	matches, err := osiris.Join(facts, changes, osiris.JoinKey{Left: 1, Right: 0}, osiris.JoinKey{Left: 2, Right: 1})
	if err != nil {
		return err
	}

	if err := osiris.OnMatch(matches, func(row osiris.Tuple) {
		g.journal.record(row[0].Payload(), row[3].Payload())
	}); err != nil {
		return err
	}

	previous := g.talk.EventChanged
	g.talk.EventChanged = func(id uint32, value bool) {
		if previous != nil {
			previous(id, value)
		}

		event, err := osiris.NewValue(osiris.TypeDialogEvent, id)
		if err != nil {
			log.Printf("dialogue event %d: %v", id, err)
			return
		}

		var flag uint32
		if value {
			flag = 1
		}

		state, _ := osiris.NewValue(osiris.TypeInteger, flag)
		change := osiris.Tuple{event, state}
		changes.Insert(change)
		changes.Remove(change)
	}

	return nil
}

func (j *journal) record(id, status uint32) {
	if _, ok := j.quests[id]; !ok || j.status[id] == status {
		return
	}

	// A failure or completion event can target many quests at once. It
	// must not reveal quests the player has never accepted.
	if status == 1 {
		if j.status[id] != 0 {
			return
		}

		j.entries = append(j.entries, id)
	} else if j.status[id] != 1 || (status != 2 && status != 3) {
		return
	}

	j.status[id] = status
	j.page = slices.Index(j.entries, id)

	j.latest = j.page
	if j.hideCompleted && status == 3 {
		j.selectPage(0)
	}

	j.scroll = 0
	j.unread = true
}

var journalClose = image.Rect(559, 431, 620, 461)
var journalFilter = image.Rect(320, 422, 367, 469)
var journalJump = image.Rect(375, 422, 422, 469)

// Keep page and latest in the unfiltered list so filtering never changes
// quest order or the identity of the last updated quest.
func (j *journal) selectPage(step int) {
	start := j.page + step
	if step == 0 {
		start = 0
		step = 1
		j.page = -1
	}

	for i := start; i >= 0 && i < len(j.entries); i += step {
		if !j.hideCompleted || j.status[j.entries[i]] != 3 {
			j.page = i
			j.scroll = 0

			return
		}
	}
}

func (j *journal) jumpLatest() {
	if len(j.entries) == 0 {
		return
	}

	j.page = j.latest
	if j.status[j.entries[j.page]] == 3 {
		j.hideCompleted = false
	}

	j.scroll = 0
}

func (g *Game) updateJournal() bool {
	j := &g.journal
	if j.panel == nil {
		return false
	}

	if j.keys.pressed(journalKey) {
		j.open = !j.open
		j.unread = false

		return true
	}

	if !j.open {
		return false
	}

	mouse := plateCursor(platePlacement(g.winW, g.winH, j.panel, false))
	click := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)

	_, wheel := ebiten.Wheel()
	switch {
	case inpututil.IsKeyJustPressed(ebiten.KeyEscape):
		j.open = false
	case click && mouse.In(journalClose):
		g.clickPlateButton(352)

		j.open = false
	case click && mouse.In(journalFilter):
		g.clickPlateButton(635)

		j.hideCompleted = !j.hideCompleted
		j.selectPage(0)
	case click && mouse.In(journalJump):
		g.clickPlateButton(643)
		j.jumpLatest()
	case inpututil.IsKeyJustPressed(ebiten.KeyLeft):
		j.selectPage(-1)
	case inpututil.IsKeyJustPressed(ebiten.KeyRight):
		j.selectPage(1)
	case wheel > 0, inpututil.IsKeyJustPressed(ebiten.KeyUp):
		j.scroll = max(0, j.scroll-1)
	case wheel < 0, inpututil.IsKeyJustPressed(ebiten.KeyDown):
		j.scroll++
	}

	return true
}

func (j *journal) draw(screen *ebiten.Image, w, h int) {
	if j.panel == nil {
		return
	}

	if !j.open {
		if j.unread {
			k := uiScale(w, h)
			j.notice.leftScaled(screen, 16*k, float64(h)-32*k, k, "Journal updated")
		}

		return
	}

	m := platePlacement(w, h, j.panel, false)
	dst := j.panel
	dst.Clear()
	blit(dst, j.paper, 0, 0)

	mouse := plateCursor(m)
	button := func(id int, box image.Rectangle, pressed bool) {
		if pressed || (mouse.In(box) && ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)) {
			id += 2
		} else if mouse.In(box) {
			id++
		}

		blit(dst, j.buttons[id], box.Min.X, box.Min.Y)
	}
	button(352, journalClose, false)
	button(635, journalFilter, j.hideCompleted)
	button(643, journalJump, false)
	j.heading.center(dst, 310, 40, "JOURNAL")

	page, total := 0, 0

	for i, key := range j.entries {
		if j.hideCompleted && j.status[key] == 3 {
			continue
		}

		total++
		if i == j.page {
			page = total
		}
	}

	if total == 0 {
		j.ink.center(dst, 310, 180, "No quests recorded.")
	} else {
		key := j.entries[j.page]
		q := j.quests[key]
		status := [...]string{"", "Active", "Failed", "Completed"}[j.status[key]]
		j.ink.center(dst, 310, 76, fmt.Sprintf("%d / %d    %s", page, total, status))
		lines := j.ink.wrap(q.Title+"\n\n"+q.Description, 470)

		const visible = 13

		j.scroll = max(0, min(j.scroll, len(lines)-visible))
		for i, line := range lines[j.scroll:min(len(lines), j.scroll+visible)] {
			j.ink.left(dst, 76, 114+i*18, line)
		}

		if total > 1 {
			j.ink.center(dst, 310, 368, "Left / Right to browse")
		}
	}

	screen.DrawImage(dst, &ebiten.DrawImageOptions{GeoM: m})
}
