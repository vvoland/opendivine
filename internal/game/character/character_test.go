// SPDX-License-Identifier: GPL-3.0-only

//go:build gamedata

package character

import (
	"testing"

	"gotest.tools/v3/assert"
)

func TestWalkStrideAndFacing(t *testing.T) {
	t.Parallel()

	c, err := Load("../../../gamedata", "wizf", "A")
	assert.NilError(t, err)

	// Each 24-frame cycle should take the same time east and southeast.
	for _, gait := range []struct {
		running bool
		speed   float64
		start   int
	}{
		{false, 4, 0},
		{true, 8, 2400},
	} {
		for cycle, dy := range []float64{0, gait.speed} {
			first := gait.start + []int{15, 13}[cycle]*24
			for tick := range 24 {
				c.Step(gait.speed, dy, gait.running)
				assert.Equal(t, c.layerFrame(0), first+tick)
			}
		}
	}

	// A shallow southeast leg should not snap to the diagonal, even at rest.
	c.Step(4, 2, false)
	assert.Equal(t, c.layerFrame(0), 14*24)
	c.Step(0, 0, false)
	assert.Equal(t, c.layerFrame(0), 1440+14*16)
	c.Step(8, 0, true)
	c.Step(0, 0, true)
	assert.Equal(t, c.layerFrame(0), 1440+15*16)
	// Idle holds each frame twice and reverses after the last frame.
	for tick := 1; tick <= 32; tick++ {
		c.Step(0, 0, false)
		assert.Equal(t, c.layerFrame(0), 1440+15*16+min(tick/2, 30-tick/2))
	}
}
