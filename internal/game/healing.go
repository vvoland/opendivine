// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"log"
	"slices"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"grono.dev/opendivine/pkg/assets/assetid"
	"grono.dev/opendivine/pkg/assets/story"
)

type healingService struct {
	buttons map[int]*ebiten.Image
	message string
	fee     int
	notice  bool
}

func (g *Game) offerHealing(speaker story.Value) {
	e := g.talk.entries
	if !g.talk.Active() || e.actors[g.talk.speaker] != speaker || g.player.Startup == nil {
		return
	}

	price, priced := e.FirstInt("HelpCosts", speaker)

	attitude, known := e.FirstInt("Attitude", speaker)
	if !priced || price < 0 || !known {
		return
	}

	h := &g.healing

	labels := g.bag.art.labels
	if !strings.Contains(labels[675], "%d") || labels[646] == "" {
		log.Print("missing healing messages")
		return
	}

	if h.buttons == nil {
		buttons, err := creatorImages(g.cfg.GamedataDir, assetid.Controls, assetid.ConfirmButton, assetid.CancelButton)
		if err != nil {
			log.Printf("healing controls: %v", err)
			return
		}

		h.buttons = buttons
	}
	// SetGameHelpCosts caps healing separately from identification and repair.
	switch {
	case attitude >= 90:
		price = 0
	case attitude >= 70:
		price = min(price, 150)
	}

	h.fee = price
	h.notice = false
	h.message = strings.Replace(labels[675], "%d", strconv.Itoa(price), 1)
}

func (g *Game) answerHealing(accept bool) {
	h := &g.healing
	if h.message == "" {
		return
	}

	h.message = ""
	if h.notice || !accept {
		return
	}

	// Each unit of the gold class occupies one inventory index, even when
	// shown as a single pile. Check the full fee before removing anything.
	const gold = 773

	var coins []int
	for i, class := range g.bag.items {
		if len(coins) == h.fee {
			break
		}

		if class == gold {
			coins = append(coins, i)
		}
	}

	if len(coins) < h.fee {
		if id, ok := g.talk.entries.Symbol(story.Value{Type: uint32(story.SymbolDialogEvent), Text: "DIALOG_EVENT_npc_heal_me_declined"}); ok {
			g.talk.SetEvent(id, true)
		}

		h.notice = true
		h.message = g.bag.art.labels[646]

		return
	}

	for _, i := range slices.Backward(coins) {
		g.removeItem(i)
	}

	if len(coins) > 0 {
		g.syncCarried(gold)
	}

	stats := g.player.Startup
	stats.HP = stats.MaxHP
}
