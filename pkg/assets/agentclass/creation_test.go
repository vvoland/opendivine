// SPDX-License-Identifier: GPL-3.0-only

package agentclass

import (
	"testing"

	"gotest.tools/v3/assert"
)

func TestOrigins(t *testing.T) {
	t.Parallel()

	origins := Origins()
	assert.Equal(t, len(origins), 6)

	portraits := map[int]bool{}

	for i, o := range origins {
		assert.Equal(t, o.Class, []string{"warm", "wizm", "surm", "warf", "wizf", "surf"}[i])
		assert.Equal(t, o.Stats.HP, []int{60, 40, 50}[i%3])
		assert.Equal(t, o.Stats.Mana, []int{30, 90, 40}[i%3])
		assert.Equal(t, o.Stats.Offense, []int{8, 6, 10}[i%3])
		assert.Equal(t, o.Stats.Defense, []int{6, 6, 12}[i%3])
		assert.Equal(t, string(o.Skills[0]), []string{"IncreasedDamage", "Summonrats", "Backstabbing", "IncreasedRange", "Meteorstrike", "Identify"}[i])

		for _, id := range o.Portraits {
			assert.Assert(t, !portraits[id])
			portraits[id] = true
		}

	}

	assert.Equal(t, len(portraits), 26)
}
