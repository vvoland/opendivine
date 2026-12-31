// SPDX-License-Identifier: GPL-3.0-only

//go:build gamedata

package character

import (
	"testing"

	"gotest.tools/v3/assert"
)

func TestDaggerIdle(t *testing.T) {
	t.Parallel()

	c, err := Load("../../../gamedata", "warm", "A", "B", "C", "D")
	assert.NilError(t, err)

	c.Combat = true
	c.Step(0, 0, false)
	assert.Equal(t, c.AnimSlot, 6)
	assert.Equal(t, c.layerFrame(2), -1)
	c.Equip = CharacterEquipment{Weapon: 'K', WeaponSub: 'H', WeaponCls: 'B', WeaponHand: 1}

	// The knife's KHB code pairs a K swing with an H holding pose.
	assert.Equal(t, composeLayerNames(2, c.Equip)[2], "MKCB")

	for _, gait := range []struct {
		running bool
		weapon  string
	}{
		{false, "MGCB"},
		{true, "MZCB"},
	} {
		blade := c.Layers[2]
		group, ok := blade.byName[gait.weapon]
		assert.Assert(t, ok)

		stride := blade.key.Groups[group]
		c.Combat = false
		c.Step(0, 0, false)
		assert.Equal(t, c.AnimSlot, 0)
		assert.Equal(t, c.layerFrame(2), -1)
		c.Step(4, 0, gait.running)
		assert.Equal(t, c.layerFrame(2), -1)

		c.Combat = true
		for range 24 {
			c.Step(4, 0, gait.running)
			frame := c.layerFrame(2)
			assert.Assert(t, frame >= stride.Start && frame < stride.End, "frame %d outside %s", frame, gait.weapon)
			img, _ := c.layerSprite(2, frame)
			assert.Assert(t, img != nil)
		}

		for range 32 {
			c.Step(0, 0, false)

			for i, name := range []string{"MHA0", "MHB0", "MHCB", "MHD0"} {
				group, ok := c.Layers[i].byName[name]
				assert.Assert(t, ok, "missing idle group %s", name)

				idle := c.Layers[i].key.Groups[group]
				frame := c.layerFrame(i)
				assert.Assert(t, frame >= idle.Start && frame < idle.End, "frame %d outside %s", frame, name)
			}
		}
	}
}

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
