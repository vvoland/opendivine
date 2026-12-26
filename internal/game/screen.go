// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"log"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"grono.dev/opendivine/internal/game/audio"
)

// Screen is the unit of high-level state in OpenDivine: main menu,
// in-world simulation, future load/save UI, etc. The shell forwards
// ebiten's Update/Draw/Layout to whichever screen is active.
//
// A Screen returns a non-nil *next* from Update to swap itself out;
// returning the special sentinel ScreenQuit terminates the program.
type Screen interface {
	Update() (next Screen, err error)
	Draw(*ebiten.Image)
	Layout(outW, outH int) (int, int)
}

// ScreenQuit, returned from a Screen.Update, asks the shell to exit
// via ebiten.Termination on the next tick.
var ScreenQuit Screen = quitSentinel{}

type quitSentinel struct{}

func (quitSentinel) Update() (Screen, error)    { return nil, nil }
func (quitSentinel) Draw(*ebiten.Image)         {}
func (quitSentinel) Layout(w, h int) (int, int) { return w, h }

type gameScreen struct {
	g     *Game
	music *audio.MusicManager
}

func (s gameScreen) Update() (Screen, error) {
	g := s.g
	if g.noticeTicks > 0 {
		g.noticeTicks--
	}

	save := g.controls.pressed(quickSaveKey)
	if !save && !g.controls.pressed(quickLoadKey) {
		return nil, g.Update()
	}

	path, err := quicksavePath()
	if err == nil && save {
		err = g.save(path)
		g.saveNotice = "Game saved"
	} else if err == nil {
		var loaded *Game

		loaded, err = loadGame(g.cfg, path)
		if err == nil {
			loaded.startRegionMusic(s.music)
			loaded.saveNotice, loaded.noticeTicks = "Game loaded", 3*engineTPS

			return gameScreen{g: loaded, music: s.music}, nil
		}
	}

	if err != nil {
		log.Printf("quicksave: %v", err)

		g.saveNotice = "Cannot load game"
		if save {
			g.saveNotice = "Cannot save: " + err.Error()
		}
	}

	g.noticeTicks = 3 * engineTPS

	return nil, nil
}
func (s gameScreen) Draw(dst *ebiten.Image)     { s.g.Draw(dst) }
func (s gameScreen) Layout(w, h int) (int, int) { return s.g.Layout(w, h) }

// shell is the top-level ebiten.Game. It holds a single active Screen
// and forwards lifecycle methods to it, handling Screen swaps and the
// ScreenQuit sentinel.
type shell struct {
	current Screen
	pending Screen
	music   *audio.MusicManager
}

func (s *shell) Update() error {
	// Several updates can share a frame. Don't repeat a transition.
	if s.pending == nil {
		next, err := s.current.Update()
		if err != nil {
			return err
		}

		if next == ScreenQuit {
			return ebiten.Termination
		}

		s.pending = next
	}

	if s.music != nil {
		s.music.Update(time.Second / engineTPS)
	}

	return nil
}

func (s *shell) Draw(screen *ebiten.Image) { s.current.Draw(screen) }

func (s *shell) Layout(w, h int) (int, int) {
	// Switch before sizing the frame so Draw always gets its own layout.
	if s.pending != nil {
		s.current, s.pending = s.pending, nil
	}

	return s.current.Layout(w, h)
}
