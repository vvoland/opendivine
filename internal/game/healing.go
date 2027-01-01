// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"log"
	"slices"
	"strconv"
	"strings"

	"grono.dev/opendivine/pkg/assets/assetid"
	"grono.dev/opendivine/pkg/assets/story"
)

type healingService struct {
	prices map[story.Value]int
	healingPanel
	message string
	fee     int
	notice  bool
}

func (g *Game) offerHealing(speaker story.Value) {
	e := g.talk.entries
	if !g.talk.Active() || e.actors[g.talk.speaker] != speaker || g.player.Startup == nil {
		return
	}

	price, priced := g.healing.prices[speaker]
	if !priced || price < 0 {
		return
	}

	h := &g.healing

	labels := g.bag.art.labels

	quote := labels[assetid.HealingCostLabel]
	if !strings.Contains(quote, "%d") {
		log.Printf("healing: missing or invalid interface message %d in text.cmp", assetid.HealingCostLabel)
		return
	}

	if labels[assetid.InsufficientGoldLabel] == "" {
		log.Printf("healing: missing interface message %d in text.cmp", assetid.InsufficientGoldLabel)
		return
	}

	if err := h.loadButtons(); err != nil {
		log.Printf("healing controls: %v", err)
		return
	}

	h.fee = price
	h.notice = false
	h.message = strings.Replace(quote, "%d", strconv.Itoa(price), 1)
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
		h.message = g.bag.art.labels[assetid.InsufficientGoldLabel]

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
