// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"image"
	"testing"

	"gotest.tools/v3/assert"
)

func TestScrollDragBounds(t *testing.T) {
	t.Parallel()

	control := scrollControl{track: image.Rect(10, 40, 29, 180), minimum: 20}
	bar := control.bar(55, 10, 20)

	var drag scrollDrag

	grab := bar.thumb.Min.Add(image.Pt(4, 8))
	assert.Assert(t, drag.start(bar, grab))
	assert.Equal(t, bar.position(grab.Y-drag.offset), 20)
	assert.Equal(t, bar.position(-50-drag.offset), 0)
	assert.Equal(t, bar.position(250-drag.offset), 45)

	short := control.bar(4, 10, 0)
	drag = scrollDrag{}
	assert.Assert(t, !drag.start(short, grab))
	assert.Equal(t, short.position(250), 0)
}
