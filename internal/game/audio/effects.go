// SPDX-License-Identifier: GPL-3.0-only

package audio

import (
	"bytes"
	"log"
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2/audio/wav"
	"grono.dev/opendivine/pkg/assets/nsound"
)

// PlayEffect plays an independent one-shot, if the class has one.
func (m *MusicManager) PlayEffect(key nsound.Key) {
	v, ok := m.effects.Pick(key, rand.Float64())
	if !ok {
		return
	}

	data, err := m.arc.Read(v.Path)
	if err != nil {
		log.Printf("sound effect: %v", err)
		return
	}

	stream, err := wav.DecodeWithSampleRate(SampleRate, bytes.NewReader(data))
	if err != nil {
		log.Printf("sound effect %s: %v", v.Path, err)
		return
	}

	player, err := Context().NewPlayer(stream)
	if err != nil {
		log.Printf("sound effect %s: %v", v.Path, err)
		return
	}

	player.SetVolume(v.Volume)
	player.Play()
}
