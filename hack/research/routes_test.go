// SPDX-License-Identifier: GPL-3.0-only

//go:build linux

package main

import (
	"image"
	"image/jpeg"
	"os"
	"path/filepath"
	"testing"

	"gotest.tools/v3/assert"
)

func TestReplayStopsAtFirstUnexpectedScreen(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()

	for name, level := range map[string]byte{"creator": 80, "loading": 0} {
		img := image.NewGray(image.Rect(0, 0, 32, 32))
		for i := range img.Pix {
			img.Pix[i] = level
		}

		file, err := os.Create(filepath.Join(dir, name))
		assert.NilError(t, err)
		assert.NilError(t, jpeg.Encode(file, img, nil))
		assert.NilError(t, file.Close())
	}

	r := route{"menu", []recording{{input{action: "click"}, filepath.Join(dir, "creator")}, {input{action: "click"}, "warrior"}}}

	var sent int

	ok, err := r.replay("menu", func(input) (string, error) {
		sent++
		return filepath.Join(dir, "loading"), nil
	})
	assert.NilError(t, err)
	assert.Assert(t, !ok)
	assert.Equal(t, sent, 1)
}
