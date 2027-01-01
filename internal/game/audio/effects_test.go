// SPDX-License-Identifier: GPL-3.0-only

package audio

import (
	"bytes"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2/audio/wav"
	"gotest.tools/v3/assert"
	"grono.dev/opendivine/internal/testutils"
	"grono.dev/opendivine/pkg/assets/nsound"
)

func TestShippedSoundEffects(t *testing.T) {
	t.Parallel()
	m, err := NewMusicManager(testutils.TestGameData(t))
	assert.NilError(t, err)

	defer m.Close()

	for _, tc := range []struct {
		domain nsound.Domain
		id     int
		event  nsound.Event
		draw   float64
		name   string
	}{
		{nsound.Objects, 182, nsound.Use, 0, "ChestOpen.wav"},
		{nsound.Objects, 94, nsound.Use, 0, "StatueLiftOff.wav"},
		{nsound.Story, 518, 0, 0, "StatueMechanism.wav"},
		{nsound.Objects, 773, nsound.Move, 0, "Coin2.wav"},
		{nsound.Objects, 182, nsound.Close, 0, "ChestClose.wav"},
		{nsound.Objects, 139, nsound.Break, 0.1, "BarrelBreak.wav"},
		{nsound.Objects, 139, nsound.Break, 0.9, "BarrelBreak02.wav"},
		{nsound.Actors, 0, 1002, 0, "StoneW01.wav"},
		{nsound.Actors, 0, 1009, 0, "StoneR01.wav"},
		{nsound.UI, 7, 10, 0, "MMScroll.wav"},
	} {
		v, ok := m.effects.Pick(nsound.Key{Domain: tc.domain, Object: tc.id, Event: tc.event}, tc.draw)
		assert.Assert(t, ok, "missing %s", tc.name)
		assert.Assert(t, strings.HasSuffix(v.Path, tc.name), v.Path)
		data, err := m.arc.Read(v.Path)
		assert.NilError(t, err)
		stream, err := wav.DecodeWithSampleRate(SampleRate, bytes.NewReader(data))
		assert.NilError(t, err)
		assert.Assert(t, stream.Length() > 0)
	}
}
