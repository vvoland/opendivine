module grono.dev/opendivine

go 1.26.0

// Use native custom cursors until Ebitengine ships support.
replace github.com/hajimehoshi/ebiten/v2 => github.com/vvoland/ebiten/v2 v2.11.0-alpha.0.20261216185303-9940df54185b

require (
	github.com/anchore/go-lzo v0.1.1
	github.com/hajimehoshi/ebiten/v2 v2.10.7
	golang.org/x/image v0.49.0
	gotest.tools/v3 v3.5.2
)

require (
	github.com/ebitengine/gomobile v0.0.0-20260820040257-d11f821a26a6 // indirect
	github.com/ebitengine/hideconsole v1.0.0 // indirect
	github.com/ebitengine/oto/v3 v3.5.1 // indirect
	github.com/ebitengine/purego v0.11.3 // indirect
	github.com/google/go-cmp v0.5.9 // indirect
	github.com/jfreymuth/oggvorbis v1.0.5 // indirect
	github.com/jfreymuth/pulse v0.1.3 // indirect
	github.com/jfreymuth/vorbis v1.0.2 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/text v0.45.0 // indirect
)
