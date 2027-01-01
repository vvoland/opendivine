// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"bytes"
	"io"
	"testing"
	"time"

	"github.com/hajimehoshi/ebiten/v2/audio/vorbis"
	"github.com/hajimehoshi/ebiten/v2/audio/wav"
	"gotest.tools/v3/assert"
	"grono.dev/opendivine/internal/game/audio"
	"grono.dev/opendivine/internal/testutils"
	"grono.dev/opendivine/pkg/assets/agentclass"
	"grono.dev/opendivine/pkg/assets/apacked"
	"grono.dev/opendivine/pkg/assets/assetid"
	"grono.dev/opendivine/pkg/skill"
)

func TestCreatorSelectionAudio(t *testing.T) {
	t.Parallel()

	var sounds selectionAudio
	sounds.load(testutils.TestGameData(t))

	seen := map[string]bool{}

	for _, origin := range agentclass.Origins() {
		name := assetid.HeroIntroductions[origin.Class]
		assert.Assert(t, !seen[name], origin.Class)
		seen[name] = true
		effect, err := wav.DecodeWithSampleRate(audio.SampleRate, bytes.NewReader(sounds.effects[origin.Class]))
		assert.NilError(t, err, origin.Class)
		size, err := io.Copy(io.Discard, effect)
		assert.NilError(t, err)
		assert.Assert(t, size > 0)

		stream, err := vorbis.DecodeF32(bytes.NewReader(sounds.voices[origin.Class]))
		assert.NilError(t, err, origin.Class)
		n, err := io.Copy(io.Discard, stream)
		assert.NilError(t, err)
		assert.Assert(t, n > 0)
	}
}

func TestCreatorStartsSelectedHeroWithVisibleSpawn(t *testing.T) {
	t.Parallel()
	dir := testutils.TestGameData(t)
	spawn, err := ReadSpawn(dir)
	assert.NilError(t, err)

	menu := &menuScreen{cfg: Config{
		GamedataDir: dir, Class: "surm", Region: spawn.Region,
		PosX: spawn.X, PosY: spawn.Y, Zoom: 1, Dir: -1, WalkFrame: -1, Slot: -1,
	}}
	c, err := newCreator(menu)
	assert.NilError(t, err)
	assert.Equal(t, c.slot, -1)
	assert.Equal(t, c.difficulty, 1)

	for slot, hero := range c.heroes {
		if hero.origin.Class == "wizf" {
			c.slot = slot
		}
	}

	assert.Assert(t, c.slot >= 0)
	c.name, c.portrait, c.difficulty = " Mira ", 1, 2
	loading, err := c.startGame()
	assert.NilError(t, err)
	assert.Assert(t, loading.backdrop != nil)
	w, h := loading.Layout(1920, 1080)
	assert.Equal(t, w, 1024)
	assert.Equal(t, h, 768)

	var next Screen
	for deadline := time.Now().Add(10 * time.Second); next == nil && time.Now().Before(deadline); {
		next, err = loading.Update()
		assert.NilError(t, err)

		if next == nil {
			time.Sleep(time.Millisecond)
		}
	}

	world, ok := next.(gameScreen)
	assert.Assert(t, ok)

	g := world.g

	// The first frame must show the spawn, but not unexplored terrain.
	s := g.shrouds[spawn.Region]
	assert.Assert(t, s != nil)

	spawnCorner := int(spawn.Y/cellPx)*shroudWidth + int(spawn.X/cellPx)
	assert.Equal(t, s.levels[spawnCorner].darkness(), byte(0))
	assert.Equal(t, s.levels[0].darkness(), byte(fullDarkness))

	assert.Equal(t, menu.cfg.Class, "surm")
	assert.Equal(t, g.difficulty, 2)
	assert.Equal(t, g.player.Portrait, assetid.FemaleMagePortraits[1])
	assert.Equal(t, g.player.Startup.Name, "Mira")
	assert.Equal(t, g.player.Startup.Mana, 90)
	assert.Equal(t, g.player.StartingSkills, [2]skill.ID{skill.Meteorstrike, skill.Bless})
}

func TestCreatorFinishWalkOnReselection(t *testing.T) {
	t.Parallel()

	origin := agentclass.Origin{Tracks: assetid.HeroTracks{0, 1, 2, 3, 4}}
	c := creator{slot: -1, heroes: []stageHero{{origin: origin}}, animations: &apacked.File{Records: []apacked.Record{
		{FrameCount: 4}, {FrameCount: 3}, {FrameCount: 4}, {FrameCount: 3}, {FrameCount: 4},
	}}}
	hover := -1
	figure := &c.heroes[0].figure
	nextPose := func(track, frame int) {
		t.Helper()

		previous := *figure

		for range engineTPS {
			c.advanceStage(hover)

			if figure.track != previous.track || figure.frame != previous.frame {
				assert.Equal(t, figure.track, track)
				assert.Equal(t, figure.frame, frame)

				return
			}
		}

		t.Fatalf("stuck on track %d frame %d", previous.track, previous.frame)
	}

	c.advanceStage(hover)
	assert.Equal(t, figure.track, assetid.TrackIdle)
	assert.Equal(t, figure.frame, 0)
	nextPose(assetid.TrackIdle, 1)
	// Hover preserves the breathing cycle.
	hover = 0

	nextPose(assetid.TrackHover, 1)
	nextPose(assetid.TrackHover, 2)

	hover = -1
	c.slot = 0

	nextPose(assetid.TrackApproach, 0)
	nextPose(assetid.TrackApproach, 1)
	// Deselect mid-approach. Finish walking forward before returning.
	c.slot = -1

	nextPose(assetid.TrackApproach, 2)
	nextPose(assetid.TrackApproach, 3)
	nextPose(assetid.TrackSelected, 0)
	nextPose(assetid.TrackReturn, 0)
	nextPose(assetid.TrackReturn, 1)
	// Reselect mid-return. Reach idle before approaching again.
	c.slot = 0

	nextPose(assetid.TrackReturn, 2)
	nextPose(assetid.TrackReturn, 3)
	nextPose(assetid.TrackIdle, 0)

	for frame := range 4 {
		nextPose(assetid.TrackApproach, frame)
	}

	for _, frame := range []int{0, 1, 2, 1} {
		nextPose(assetid.TrackSelected, frame)
	}
}
