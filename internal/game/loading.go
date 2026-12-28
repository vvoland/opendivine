// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"bytes"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"grono.dev/opendivine/pkg/assets/tga"
)

type loadResult struct {
	game *Game
	err  error
}

type loadingScreen struct {
	creator       *creator
	backdrop      *ebiten.Image
	empty, filled *ebiten.Image
	lines         []string
	ticks         int
	loaded        *Game
	ready         <-chan loadResult
}

func (c *creator) startGame() (*loadingScreen, error) {
	cfg := c.selection()

	backdrop, err := loadMenuBackdrop(cfg.GamedataDir, 1024)
	if err != nil {
		return nil, fmt.Errorf("load game backdrop: %w", err)
	}

	empty, err := loadBar(cfg.GamedataDir, "load_screen_a.tga")
	if err != nil {
		return nil, err
	}

	filled, err := loadBar(cfg.GamedataDir, "load_screen_b.tga")
	if err != nil {
		return nil, err
	}

	ready := make(chan loadResult, 1)

	go func() {
		g, err := New(cfg)
		ready <- loadResult{game: g, err: err}
	}()

	return &loadingScreen{creator: c, backdrop: backdrop, ready: ready, empty: empty, filled: filled, lines: loadingHint(cfg.GamedataDir, &c.normal)}, nil
}

func loadBar(dir, name string) (*ebiten.Image, error) {
	f, err := os.Open(filepath.Join(dir, "static", name))
	if err != nil {
		return nil, err
	}
	defer f.Close()

	img, err := tga.Decode(f)
	if err != nil {
		return nil, fmt.Errorf("decode loading bar %q: %w", name, err)
	}
	// The 24-bit artwork uses black for the transparent margins.
	for i := 0; i < len(img.Pix); i += 4 {
		if img.Pix[i]|img.Pix[i+1]|img.Pix[i+2] == 0 {
			img.Pix[i+3] = 0
		}
	}

	return ebiten.NewImageFromImage(img), nil
}

func loadingHint(dir string, font *plateFont) []string {
	data, err := os.ReadFile(filepath.Join(localizationDir(dir), "hints.txt"))
	if err != nil || len(bytes.TrimSpace(data)) == 0 {
		return nil
	}

	hints := strings.Split(strings.TrimSpace(string(data)), "\n")

	var lines []string

	line := ""
	for word := range strings.FieldsSeq(hints[rand.IntN(len(hints))]) {
		if line != "" && font.width(line+" "+word) > 460 {
			lines = append(lines, line)
			line = ""
		}

		line = strings.TrimSpace(line + " " + word)
	}

	return append(lines, line)
}

func (s *loadingScreen) Layout(w, h int) (int, int) {
	size := s.backdrop.Bounds().Size()

	return size.X, size.Y
}

func (s *loadingScreen) Draw(dst *ebiten.Image) {
	blit(dst, s.backdrop, 0, 0)

	size := dst.Bounds().Size()
	bounds := s.empty.Bounds()
	x, y := (size.X-bounds.Dx())/2, size.Y-bounds.Dy()
	blit(dst, s.empty, x, y)
	// Animate the reveal while waiting; only fill the last segment when ready.
	if s.loaded == nil {
		bounds.Max.X = 75 + min(450, s.ticks*18)
	}

	blit(dst, s.filled.SubImage(bounds).(*ebiten.Image), x, y)

	font := &s.creator.normal
	for i, line := range s.lines {
		font.left(dst, (size.X-font.width(line))/2, y+26-13*(len(s.lines)-1-i), line)
	}
}

func (s *loadingScreen) Update() (Screen, error) {
	if s.loaded != nil {
		s.loaded.startWorldAudio(s.creator.menu.music)
		return gameScreen{g: s.loaded, music: s.creator.menu.music}, nil
	}

	s.ticks++
	select {
	case result := <-s.ready:
		if result.err != nil {
			return nil, fmt.Errorf("new game: %w", result.err)
		}

		s.loaded = result.game

		return nil, nil
	default:
		return nil, nil
	}
}
