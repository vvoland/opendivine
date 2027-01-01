// SPDX-License-Identifier: GPL-3.0-only

package game

import "grono.dev/opendivine/pkg/assets/story"

type storyTimer struct {
	Name      string
	Remaining uint32
}

// Test for zero before decrementing. Actions can launch new timers, which
// must not start counting down during this same world tick.
func (g *Game) tickTimers() {
	var expired []string

	live := g.timers[:0]
	for _, timer := range g.timers {
		if timer.Remaining == 0 {
			expired = append(expired, timer.Name)
			continue
		}

		timer.Remaining--
		live = append(live, timer)
	}

	g.timers = live

	for _, name := range expired {
		g.talk.entries.emit("TimerFinished", story.Value{Type: uint32(story.SymbolEngine), Text: "ENGINE_GAME"}, story.Value{Type: 3, Text: name})
	}
}
