// SPDX-License-Identifier: GPL-3.0-only

//go:build gamedata

package dialogue

import (
	"os"
	"testing"

	"gotest.tools/v3/assert"
)

func TestInstalledDialogue(t *testing.T) {
	t.Parallel()

	const (
		base    = "../../../gamedata/"
		english = base + "localizations/english/"
	)

	text, err := os.ReadFile(english + "dialogtxt.dat")
	assert.NilError(t, err)
	lines, err := DecodeText(text)
	assert.NilError(t, err)
	graph, err := os.ReadFile(english + "dialogs.div")
	assert.NilError(t, err)
	state, err := os.ReadFile(base + "main/startup/dialogs.000")
	assert.NilError(t, err)

	s, err := Decode(graph, state, lines)
	assert.NilError(t, err)
	assert.Equal(t, len(s.nodes), 7583)

	check := func(answer uint32, replies ...uint32) {
		t.Helper()
		assert.Assert(t, s.Active())
		assert.Equal(t, s.Answer().Index, answer)
		assert.Equal(t, s.ReplyCount(), len(replies))

		for i, want := range replies {
			assert.Equal(t, s.Reply(i).Index, want)
		}
	}

	// Original-game capture: leave, thank the healer, say goodbye.
	var voices []string

	s.OnVoice = func(name string) { voices = append(voices, name) }
	assert.Assert(t, s.Start(159))
	check(7194, 7205, 7186, 7189)
	s.Choose(2)
	check(7228, 7233, 7235)
	s.Choose(0)
	check(7234, 7229, 7231)
	s.Choose(1)
	assert.Assert(t, !s.Active())

	// The greeting is one-shot. Asking who rescued us adds a new topic
	// that the old scripted conversation never offered.
	assert.Assert(t, s.Start(159))
	check(7195, 7205, 7186, 7189)
	assert.DeepEqual(t, voices, []string{"fd_1", "fd_12", "fd_14", "", ""})
	s.Choose(0)
	check(7206, 7207, 7186, 7189)
	s.Choose(0)
	check(7208, 7186, 7189)
	assert.Assert(t, s.flags[126])
	s.Close()
	progress := s.Progress()
	s, err = Decode(graph, state, lines)
	assert.NilError(t, err)

	s.EventChanged = func(uint32, bool) { t.Fatal("load replayed a dialogue action") }
	assert.NilError(t, s.RestoreProgress(progress))
	assert.Assert(t, s.flags[126])
	assert.Assert(t, s.Start(159))
	check(7195, 7186, 7189)

	_, err = Decode(graph[:len(graph)-1], state, lines)
	assert.Assert(t, err != nil)
	_, err = Decode(graph, state[:len(state)-1], lines)
	assert.Assert(t, err != nil)
}
