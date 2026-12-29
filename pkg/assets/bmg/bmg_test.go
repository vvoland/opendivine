// SPDX-License-Identifier: GPL-3.0-only

package bmg

import (
	"image"
	"testing"

	"gotest.tools/v3/assert"
	"grono.dev/opendivine/pkg/assets/nsound"
)

func TestQuotedControlName(t *testing.T) {
	t.Parallel()

	forms, err := Decode([]byte(`name "View" begin form
		begin button name "end button { next }" end button position (-2, 4)
	end form`))
	assert.NilError(t, err)

	b := forms["View"].Child("button", -1)
	assert.Assert(t, b != nil)
	assert.Equal(t, b.Name, "end button { next }")
	assert.Equal(t, b.Pos, image.Pt(-2, 4))
}

func TestSharedArtworkKeepsSeparateControls(t *testing.T) {
	t.Parallel()

	forms, err := Decode([]byte(`{ name "unused" begin form }
 name "Left" begin form begin button normal image list 8 index 12
 pressed image list 8 index 18 highlight image list 8 index 15
 mouseclick callback id 3 clicksound (2, 4, 0, 9) end button position (1, 2) end form
 name "Right" begin form begin button normal image list 8 index 12
 mouseclick callback id 3 tooltip 20 end button position (30, 5) end form`))
	assert.NilError(t, err)

	a, b := forms["Left"].Child("button", 3), forms["Right"].Child("button", 3)
	assert.Assert(t, a != nil && b != nil)
	assert.Equal(t, a.Normal, b.Normal)
	assert.Equal(t, a.Highlight.Index, 15)
	assert.Equal(t, a.Pressed.Index, 18)
	assert.Equal(t, a.Click, nsound.Key{Domain: nsound.UI, Object: 4, Event: 9})
	assert.Equal(t, b.Click, nsound.Key{})
	assert.Equal(t, b.Pos, image.Pt(30, 5))
	assert.Equal(t, b.Tooltip, uint32(20))
}
