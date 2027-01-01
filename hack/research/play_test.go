// SPDX-License-Identifier: GPL-3.0-only

//go:build linux

package main

import (
	"encoding/json"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"gotest.tools/v3/assert"
)

func screenshot(t *testing.T, level byte) string {
	t.Helper()

	img := image.NewGray(image.Rect(0, 0, 32, 32))
	for i := range img.Pix {
		img.Pix[i] = level
	}

	path := filepath.Join(t.TempDir(), "screen.png")
	f, err := os.Create(path)
	assert.NilError(t, err)
	assert.NilError(t, png.Encode(f, img))
	assert.NilError(t, f.Close())

	return path
}

func modelServer(t *testing.T, reply string) string {
	t.Helper()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/chat/completions" {
			http.NotFound(w, r)
			return
		}

		json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{
			"finish_reason": "stop", "message": map[string]string{"content": reply},
		}}})
	}))
	t.Cleanup(srv.Close)

	return srv.URL
}

func TestUntrustedModelInput(t *testing.T) {
	t.Parallel()
	frame := screenshot(t, 0)
	p := player{frame: frame}
	err := p.drive(t.Context(), modelServer(t, `{"action":"key","target":"Escape"}`), "test", "inspect", 1)
	assert.ErrorContains(t, err, "unsupported action")

	_, err = locate(t.Context(), modelServer(t, `{"x":1001,"y":0}`), "test", frame, "button")
	assert.ErrorContains(t, err, "outside desktop")

	point, err := locate(t.Context(), modelServer(t, `{"x":1000,"y":1000}`), "test", frame, "corner")
	assert.NilError(t, err)
	assert.DeepEqual(t, point, []string{"1023", "767"})
}
