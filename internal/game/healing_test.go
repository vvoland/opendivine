// SPDX-License-Identifier: GPL-3.0-only

//go:build playtest && gamedata

package game

import (
	"image"
	"testing"

	"gotest.tools/v3/assert"
	"grono.dev/opendivine/pkg/assets/assetid"
	"grono.dev/opendivine/pkg/assets/story"
)

func TestPlayAskForHealing(t *testing.T) {
	t.Parallel()

	const dir = "../../gamedata"

	spawn, err := ReadSpawn(dir)
	assert.NilError(t, err)
	g, err := New(Config{GamedataDir: dir, Region: spawn.Region, PosX: spawn.X, PosY: spawn.Y, Class: "warm", Zoom: 1, Dir: -1, WalkFrame: -1, Slot: -1})
	assert.NilError(t, err)
	g.Layout(1024, 768)
	assert.Assert(t, g.talkTo("Joram"))

	for _, i := range []int{2, 0, 1} {
		g.chooseReply(i)
	}
	// Supply the return and healer conditions independently of the approach.
	g.talk.SetEvent(131, true)
	g.talk.SetEvent(320, true)
	assert.Assert(t, g.talkTo("Joram"))
	assert.Equal(t, g.talk.Reply(1).Index, uint32(7232))
	g.chooseReply(1)
	assert.Assert(t, !g.talk.Event(129), "consume the transient healing request")
	assert.Equal(t, g.talk.ReplyCount(), 2)
	answer := g.talk.Answer()
	stats := g.player.Startup
	stats.HP = 30
	g.bag.items = []int{assetid.Gold}

	const quote = "Healing will cost you 150 gold, proceed?"
	assert.Equal(t, g.healing.message, quote)
	g.clickHealing(image.Pt(137, 684))
	assert.Equal(t, g.healing.message, quote)
	g.clickHealing(image.Pt(480, 406))
	assert.Equal(t, g.healing.message, "You don't have enough gold!")
	g.clickHealing(image.Pt(512, 400))
	assert.Equal(t, g.healing.message, "")
	assert.Equal(t, g.talk.Answer(), answer)
	assert.Equal(t, stats.HP, 30)
	assert.Equal(t, len(g.bag.items), 1)

	e := g.talk.entries
	joram := e.actors["Joram"]

	for range 150 {
		g.bag.items = append(g.bag.items, assetid.Gold)
	}

	g.offerHealing(joram)
	g.clickHealing(image.Pt(544, 406))
	assert.Equal(t, g.healing.message, "")
	assert.Equal(t, len(g.bag.items), 151)
	assert.Equal(t, stats.HP, 30)
	g.Layout(2*defaultWindowW, 2*defaultWindowH)
	g.offerHealing(joram)
	g.clickHealing(image.Pt(defaultWindowW-64, defaultWindowH+44))
	assert.Equal(t, len(g.bag.items), 1)
	assert.Equal(t, stats.HP, stats.MaxHP)

	// Make the service more expensive to distinguish the cap from full price.
	e.Live["HelpCosts"] = func() [][]story.Value {
		return [][]story.Value{{joram, {Type: 1, Bits: 200}, {Type: 1, Bits: 400}, {Type: 2}}}
	}
	for attitude, fee := range map[uint32]int{69: 200, 70: 150, 90: 0} {
		e.Live["Attitude"] = func() [][]story.Value { return [][]story.Value{{joram, {Type: 1, Bits: attitude}}} }

		g.dialogEventChanged(129, true)
		assert.Assert(t, g.healing.message != "")
		assert.Equal(t, g.healing.fee, fee)
		g.answerHealing(false)
	}
}
