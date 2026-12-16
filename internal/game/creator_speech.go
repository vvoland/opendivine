// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"bytes"
	"log"
	"os"

	ebaudio "github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/audio/vorbis"
	"grono.dev/opendivine/internal/game/audio"
	"grono.dev/opendivine/pkg/assets/assetid"
	"grono.dev/opendivine/pkg/assets/soundcmp"
)

type selectionSpeech struct {
	clips  map[string][]byte
	player *ebaudio.Player
}

// Keep only the six compressed introductions, not the open dialogue archive.
func (s *selectionSpeech) load(path string) {
	f, err := os.Open(path)
	if err != nil {
		log.Printf("hero introductions: %v", err)
		return
	}
	defer f.Close()

	archive, err := soundcmp.Open(f)
	if err != nil {
		log.Printf("hero introductions: %v", err)
		return
	}

	s.clips = make(map[string][]byte)

	for class, name := range assetid.HeroIntroductions {
		clip, err := archive.Read(name)
		if err != nil {
			log.Printf("hero introduction %s: %v", class, err)
			continue
		}

		s.clips[class] = clip
	}
}

func (s *selectionSpeech) play(class string) {
	s.stop()

	clip := s.clips[class]
	if len(clip) == 0 {
		return
	}

	stream, err := vorbis.DecodeF32(bytes.NewReader(clip))
	if err != nil {
		log.Printf("hero introduction %s: %v", class, err)
		return
	}

	player, err := audio.Context().NewPlayerF32(stream)
	if err != nil {
		log.Printf("hero introduction %s: %v", class, err)
		return
	}

	s.player = player
	player.Play()
}

func (s *selectionSpeech) stop() {
	if s.player != nil {
		s.player.Pause()
		s.player.Close()
		s.player = nil
	}
}
