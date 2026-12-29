// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"errors"
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"grono.dev/opendivine/pkg/assets/bmg"
)

type scrollControl struct {
	up, top, center, bottom, down plateButton
	track, content                image.Rectangle
	autoHide                      bool
	minimum                       int
}

func (s *scrollControl) load(ui *plateAssets, window *bmg.Control) error {
	v := window.Child("vertscroll", -1)
	if v == nil || window.Area.Empty() || v.Area.Empty() {
		return errors.New("missing vertical scroll area")
	}
	// BMG vertscroll declares the arrows and three thumb parts in order.
	parts := []*plateButton{&s.up, &s.top, &s.center, &s.bottom, &s.down}
	for _, c := range v.Children {
		if c.Kind != "button" || len(parts) == 0 {
			continue
		}

		b, err := ui.button(c)
		if err != nil {
			return err
		}

		*parts[0] = b
		parts = parts[1:]
	}

	if len(parts) != 0 {
		return errors.New("incomplete vertical scrollbar")
	}

	s.content = v.Area.Add(window.Area.Min).Add(window.Pos)
	s.autoHide = v.AutoHide
	box := window.Area.Add(window.Pos)
	x := box.Max.X + v.Shift - s.up.area.Dx()
	s.up.pos = image.Pt(x, box.Min.Y)
	s.down.pos = image.Pt(x, box.Max.Y-s.down.area.Dy())
	s.up.area = s.up.normal.Bounds().Add(s.up.pos)
	s.down.area = s.down.normal.Bounds().Add(s.down.pos)
	s.track = image.Rectangle{Min: image.Pt(x, s.up.area.Max.Y+v.YSpacing), Max: image.Pt(s.up.area.Max.X, s.down.pos.Y-v.YSpacing)}

	s.minimum = s.top.area.Dy() + s.center.area.Dy() + s.bottom.area.Dy()
	if s.track.Dy() < s.minimum {
		return errors.New("short vertical scrollbar")
	}

	return nil
}

type scrollBar struct {
	*scrollControl
	thumb image.Rectangle
	last  int
}

func (s *scrollControl) bar(total, visible, first int) scrollBar {
	track := s.track
	last := max(0, total-visible)
	height := max(s.minimum, track.Dy()*visible/max(total, visible))
	y := track.Min.Y + (track.Dy()-height)*min(first, last)/max(1, last)

	return scrollBar{scrollControl: s, thumb: image.Rect(track.Min.X, y, track.Max.X, y+height), last: last}
}

func (s scrollBar) position(y int) int {
	travel := s.track.Dy() - s.thumb.Dy()
	if travel <= 0 {
		return 0
	}

	return (min(travel, max(0, y-s.track.Min.Y))*s.last + travel/2) / travel
}

type scrollDrag struct {
	active bool
	offset int
}

func (d *scrollDrag) start(s scrollBar, mouse image.Point) bool {
	if s.last == 0 || !mouse.In(s.thumb) {
		return false
	}

	d.active = true
	d.offset = mouse.Y - s.thumb.Min.Y

	return true
}

func (s scrollBar) draw(dst *ebiten.Image, cursor image.Point, dragging bool) {
	if s.last == 0 && s.autoHide {
		return
	}

	s.up.draw(dst, cursor, false)
	s.down.draw(dst, cursor, false)
	hover := s.last > 0 && cursor.In(s.thumb)
	top, center, bottom := s.top.sprite(hover, dragging), s.center.sprite(hover, dragging), s.bottom.sprite(hover, dragging)
	x, y := s.thumb.Min.X, s.thumb.Min.Y
	end := s.thumb.Max.Y - bottom.Bounds().Dy()
	dst = dst.SubImage(s.thumb).(*ebiten.Image)
	blit(dst, top, x, y)

	for y += top.Bounds().Dy(); y < end; y += center.Bounds().Dy() {
		blit(dst, center, x, y)
	}

	blit(dst, bottom, x, end)
}
