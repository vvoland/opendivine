// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"bytes"
	"log"
	"os"
	"path/filepath"

	ebaudio "github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/audio/vorbis"
	"github.com/hajimehoshi/ebiten/v2/audio/wav"
	"grono.dev/opendivine/internal/game/audio"
	"grono.dev/opendivine/pkg/assets/assetid"
	"grono.dev/opendivine/pkg/assets/soundcmp"
)

type selectionAudio struct {
	voices, effects map[string][]byte
	voice, effect   *ebaudio.Player
}

func (s *selectionAudio) load(dir string) {
	s.voices = loadSelectionClips(filepath.Join(localizationDir(dir), "voice.cmp"), assetid.HeroIntroductions)
	s.effects = loadSelectionClips(filepath.Join(dir, "dat/sound.cmp"), assetid.HeroSelectionEffects)
}

func loadSelectionClips(path string, names map[string]string) map[string][]byte {
	f, err := os.Open(path)
	if err != nil {
		log.Printf("selection audio: %v", err)
		return nil
	}
	defer f.Close()

	archive, err := soundcmp.Open(f)
	if err != nil {
		log.Printf("selection audio %s: %v", path, err)
		return nil
	}

	clips := make(map[string][]byte)

	for class, name := range names {
		clip, err := archive.Read(name)
		if err != nil {
			log.Printf("selection audio %s: %v", name, err)
			continue
		}

		clips[class] = clip
	}

	return clips
}

func (s *selectionAudio) play(class string) {
	s.stop()

	if clip := s.effects[class]; len(clip) > 0 {
		stream, err := wav.DecodeWithSampleRate(audio.SampleRate, bytes.NewReader(clip))
		if err == nil {
			s.effect, err = audio.Context().NewPlayer(stream)
		}

		if err != nil {
			log.Printf("selection effect %s: %v", class, err)
		} else {
			s.effect.Play()
		}
	}

	clip := s.voices[class]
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

	s.voice = player
	player.Play()
}

func (s *selectionAudio) stop() {
	for _, player := range []*ebaudio.Player{s.voice, s.effect} {
		if player != nil {
			player.PauseAndStopReading()
		}
	}

	s.voice, s.effect = nil, nil
}
