// SPDX-License-Identifier: GPL-3.0-only

package audio

import (
	"bytes"
	"log"
	"os"

	"github.com/hajimehoshi/ebiten/v2/audio/vorbis"
	"grono.dev/opendivine/pkg/assets/soundcmp"
)

// OpenVoices indexes the selected locale once, without loading the recordings.
func (m *MusicManager) OpenVoices(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}

	archive, err := soundcmp.Open(f)
	if err != nil {
		f.Close()
		return err
	}

	m.voiceFile, m.voiceArchive = f, archive

	return nil
}

func (m *MusicManager) VoicePlaying() bool {
	return m.speech != nil && m.speech.IsPlaying()
}

func (m *MusicManager) StopVoice() {
	if m.speech != nil {
		m.speech.PauseAndStopReading()
		m.speech = nil
	}
}

// PlayVoice replaces the previous answer, even when the new one is silent.
func (m *MusicManager) PlayVoice(name string) {
	m.StopVoice()

	if name == "" || m.voiceArchive == nil {
		return
	}

	clip, err := m.voiceArchive.Read("voice/" + name + ".ogg")
	if err != nil {
		log.Printf("dialogue voice: %v", err)
		return
	}

	stream, err := vorbis.DecodeF32(bytes.NewReader(clip))
	if err != nil {
		log.Printf("dialogue voice %s: %v", name, err)
		return
	}

	player, err := Context().NewPlayerF32(stream)
	if err != nil {
		log.Printf("dialogue voice %s: %v", name, err)
		return
	}

	m.speech = player
	player.Play()
}
