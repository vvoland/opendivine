// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"bytes"
	"log"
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

func (c *creator) startGame() *loadingScreen {
	cfg := c.selection()
	ready := make(chan loadResult, 1)

	go func() {
		g, err := New(cfg)
		ready <- loadResult{game: g, err: err}
	}()

	backdrop, err := loadMenuBackdrop(cfg.GamedataDir, 1024)
	if err != nil {
		log.Printf("loading backdrop: %v", err)
	}

	s := &loadingScreen{creator: c, backdrop: backdrop, ready: ready}
	s.empty = loadBar(cfg.GamedataDir, "load_screen_a.tga")
	s.filled = loadBar(cfg.GamedataDir, "load_screen_b.tga")
	s.lines = loadingHint(cfg.GamedataDir, &c.normal)

	return s
}

func loadBar(dir, name string) *ebiten.Image {
	f, err := os.Open(filepath.Join(dir, "static", name))
	if err != nil {
		log.Print(err)
		return nil
	}
	defer f.Close()

	img, err := tga.Decode(f)
	if err != nil {
		log.Print(err)
		return nil
	}
	// The 24-bit artwork uses black for the transparent margins.
	for i := 0; i < len(img.Pix); i += 4 {
		if img.Pix[i]|img.Pix[i+1]|img.Pix[i+2] == 0 {
			img.Pix[i+3] = 0
		}
	}

	return ebiten.NewImageFromImage(img)
}

func loadingHint(dir string, font *plateFont) []string {
	data, err := os.ReadFile(filepath.Join(dir, "localizations/english/hints.txt"))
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
	if s.backdrop == nil {
		return s.creator.Layout(w, h)
	}

	size := s.backdrop.Bounds().Size()

	return size.X, size.Y
}

func (s *loadingScreen) Draw(dst *ebiten.Image) {
	if s.backdrop != nil {
		blit(dst, s.backdrop, 0, 0)
	}

	size := dst.Bounds().Size()
	if s.empty != nil && s.filled != nil {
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

		return
	}

	const text = "Loading..."

	font := &s.creator.gold
	font.left(dst, (size.X-font.width(text))/2, size.Y/2, text)
}

func (s *loadingScreen) Update() (Screen, error) {
	if s.loaded != nil {
		s.loaded.startRegionMusic(s.creator.menu.music)
		return gameScreen{g: s.loaded}, nil
	}

	s.ticks++
	select {
	case result := <-s.ready:
		if result.err != nil {
			log.Printf("new game: %v", result.err)
			return s.creator, nil
		}

		s.loaded = result.game

		return nil, nil
	default:
		return nil, nil
	}
}
