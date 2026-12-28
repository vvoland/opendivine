// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"testing"

	"gotest.tools/v3/assert"
	"grono.dev/opendivine/pkg/assets/objects"
)

func TestInventoryStacksKeepDistinctClasses(t *testing.T) {
	t.Parallel()

	catalog := &objects.Catalog{Entries: make([]objects.Object, 20)}
	catalog.Entries[19].FlagsA = objects.SQuantity
	b := inventory{items: []int{19, 7, 19, 7}, selected: 3}
	b.groupItems(catalog)
	assert.Equal(t, len(b.stacks), 3)
	assert.Equal(t, b.stacks[0], itemStack{class: 19, count: 2})
	assert.Equal(t, b.stacks[1], itemStack{class: 7, count: 1, index: 1})
	assert.Equal(t, b.stacks[2], itemStack{class: 7, count: 1, index: 3})
	assert.Equal(t, b.selected, 2)
	assert.DeepEqual(t, b.items, []int{19, 7, 19, 7})
	b.items = nil
	b.groupItems(catalog)
	assert.Equal(t, len(b.stacks), 0)
	assert.Equal(t, b.selected, 0)
}
