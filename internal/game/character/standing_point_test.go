// SPDX-License-Identifier: GPL-3.0-only

//go:build gamedata

package character

import (
	"image"
	"testing"

	"gotest.tools/v3/assert"
)

func TestHeroStandingPoints(t *testing.T) {
	t.Parallel()

	for class, want := range map[string]image.Point{
		"surm": {113, 152}, "surf": {108, 144}, "warm": {114, 152}, "warf": {108, 144}, "wizm": {113, 192}, "wizf": {108, 177},
	} {
		c, err := Load("../../../gamedata", class, "A")
		assert.NilError(t, err)
		assert.Equal(t, image.Pt(c.ClassAnchorX, c.ClassAnchorY), want, class)
	}
}
