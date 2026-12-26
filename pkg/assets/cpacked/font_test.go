// SPDX-License-Identifier: GPL-3.0-only

//go:build gamedata

package cpacked

import (
	"os"
	"testing"

	"gotest.tools/v3/assert"
)

func TestInventoryFont(t *testing.T) {
	t.Parallel()

	data, err := os.ReadFile("../../../gamedata/fonts/fontgo2.fnt")
	assert.NilError(t, err)
	font, err := DecodeFont(data)
	assert.NilError(t, err)
	assert.Equal(t, font['A'].Advance, 10)
	assert.Equal(t, font['A'].Cell.Width, 9)
	assert.Equal(t, font['A'].Cell.Height, 10)

	_, err = DecodeFont(data[:1100])
	assert.Assert(t, err != nil)
}
