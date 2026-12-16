// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"gotest.tools/v3/assert"
	"grono.dev/opendivine/internal/game/mainmenu"
)

type layoutProbe struct {
	Screen
	next           Screen
	updates, draws int
}

func (p *layoutProbe) Update() (Screen, error) {
	p.updates++
	return p.next, nil
}

func (p *layoutProbe) Draw(*ebiten.Image) { p.draws++ }

func TestCreatorLayoutStaysWithinItsFrame(t *testing.T) {
	t.Parallel()

	world := &layoutProbe{Screen: gameScreen{g: &Game{}}}
	selector := &layoutProbe{Screen: &creator{}, next: world}
	menu := &layoutProbe{Screen: &menuScreen{menu: &mainmenu.Menu{}}, next: selector}
	s := shell{current: menu}

	for _, frame := range []struct {
		screen *layoutProbe
		w, h   int
	}{
		{menu, 1920, 1080},
		{selector, 1024, 768},
		{world, 1920, 1080},
	} {
		w, h := s.Layout(1920, 1080)
		assert.Equal(t, w, frame.w)
		assert.Equal(t, h, frame.h)
		assert.NilError(t, s.Update())
		assert.NilError(t, s.Update())
		s.Draw(nil)
		assert.Equal(t, frame.screen.draws, 1)
	}

	assert.Equal(t, menu.updates, 1)
	assert.Equal(t, selector.updates, 1)
}
