// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"log"
	"sort"

	"grono.dev/opendivine/internal/game/audio"
	"grono.dev/opendivine/pkg/assets/assetid"
	"grono.dev/opendivine/pkg/assets/nsound"
)

func (g *Game) objectSound(id int, event nsound.Event) {
	if g.playSound != nil {
		g.playSound(nsound.Key{Object: id, Event: event})
	}
}

func (g *Game) playFootstep(running bool) {
	// Floor cells are sorted by world pixel origin, row first.
	x := int(g.player.X) / cellPx * cellPx
	y := int(g.player.Y) / cellPx * cellPx

	i := sort.Search(len(g.cells), func(i int) bool {
		c := g.cells[i]
		return int(c.CellY) > y || int(c.CellY) == y && int(c.CellX) >= x
	})
	if i == len(g.cells) || int(g.cells[i].CellX) != x || int(g.cells[i].CellY) != y || g.cells[i].FloorID == assetid.VoidTile {
		return
	}

	steps, ok := g.steps[g.cells[i].FloorID]
	if !ok {
		return
	}

	event := steps.Walk
	if running {
		event = steps.Run
	}

	g.playSound(nsound.Key{Domain: nsound.Actors, Event: event})
}

func (g *Game) startWorldAudio(music *audio.MusicManager) {
	if music == nil {
		return
	}

	g.playSound = music.PlayEffect
	music.StopVoice()

	if g.talk.Session != nil {
		g.talk.OnVoice = music.PlayVoice
		g.voicePlaying = music.VoicePlaying
	}

	music.FadeOut()

	if err := g.loadNamedRegion(1); err != nil {
		log.Printf("world music: %v (continuing silently)", err)
		return
	}

	var err error

	g.music, err = audio.NewRegionMusic(music, g.namedRegions[1])
	if err != nil {
		log.Printf("world music: %v (continuing silently)", err)
		return
	}

	g.updateRegionMusic()
}

func (g *Game) updateRegionMusic() {
	if g.music == nil {
		return
	}

	if err := g.music.Update(uint32(g.region), g.player.X, g.player.Y); err != nil {
		log.Printf("world music: %v", err)
	}
}
