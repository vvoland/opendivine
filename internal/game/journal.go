// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"fmt"
	"image/color"
	"log"
	"os"
	"path/filepath"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"grono.dev/opendivine/internal/game/osiris"
	"grono.dev/opendivine/pkg/assets/soundcmp"
	"grono.dev/opendivine/pkg/assets/story"
)

type journal struct {
	keys         controls
	quests       map[uint32]story.Quest
	status       map[uint32]uint32
	entries      []uint32
	page         int
	open, unread bool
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

	data, err := archive.Read("dat/english/diary_quests.txt")
	if err != nil {
		return err
	}

	quests, err := story.DecodeQuests(data)
	if err != nil {
		return err
	}

	g.journal = journal{keys: g.controls, quests: quests, status: make(map[uint32]uint32)}

	return g.bindQuestEvents()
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

	g.talk.EventChanged = func(id uint32, value bool) {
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
	j.unread = true
}

func (j *journal) update() bool {
	if j.keys.pressed(journalKey) {
		j.open = !j.open
		j.unread = false

		return true
	}

	if !j.open {
		return false
	}

	switch {
	case inpututil.IsKeyJustPressed(ebiten.KeyEscape):
		j.open = false
	case inpututil.IsKeyJustPressed(ebiten.KeyLeft) && j.page > 0:
		j.page--
	case inpututil.IsKeyJustPressed(ebiten.KeyRight) && j.page+1 < len(j.entries):
		j.page++
	}

	return true
}

func (j *journal) draw(screen *ebiten.Image, width, height int) {
	if !j.open {
		if j.unread {
			ebitenutil.DebugPrintAt(screen, "Journal updated", 16, height-32)
		}

		return
	}

	w := min(600, width-16)
	x, y := (width-w)/2, max(8, height/2-120)
	body := "No quests recorded."

	if len(j.entries) > 0 {
		id := j.entries[j.page]
		q := j.quests[id]
		status := [...]string{"", "Active", "Failed", "Completed"}[j.status[id]]
		title, _ := wrapDialogue(q.Title, (w-32)/6)
		text, _ := wrapDialogue(q.Description, (w-32)/6)
		body = fmt.Sprintf("%d / %d    %s\n\n%s\n\n%s", j.page+1, len(j.entries), status, title, text)
	}

	vector.FillRect(screen, float32(x), float32(y), float32(w), 240, color.NRGBA{183, 142, 78, 255}, false)
	vector.FillRect(screen, float32(x+2), float32(y+2), float32(w-4), 236, color.NRGBA{13, 30, 30, 255}, false)
	ebitenutil.DebugPrintAt(screen, "JOURNAL    /    Left, Right to browse    /    Esc to close", x+16, y+16)
	ebitenutil.DebugPrintAt(screen, body, x+16, y+48)
}
