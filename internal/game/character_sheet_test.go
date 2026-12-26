// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"testing"

	"gotest.tools/v3/assert"
)

func TestInventoryStacksKeepDistinctClasses(t *testing.T) {
	t.Parallel()

	b := inventory{items: []int{19, 7, 19}, selected: 2}
	b.groupItems()
	assert.Equal(t, len(b.stacks), 2)
	assert.Equal(t, b.stacks[0], itemStack{class: 19, count: 2})
	assert.Equal(t, b.stacks[1], itemStack{class: 7, count: 1})
	assert.Equal(t, b.selected, 1)
	assert.DeepEqual(t, b.items, []int{19, 7, 19})
	b.items = nil
	b.groupItems()
	assert.Equal(t, len(b.stacks), 0)
	assert.Equal(t, b.selected, 0)
}
