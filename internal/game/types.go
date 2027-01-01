// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"

	"grono.dev/opendivine/internal/game/collision"
	"grono.dev/opendivine/pkg/assets/objects"
)

const (
	defaultWindowW = 1280
	defaultWindowH = 720
	engineTPS      = 40
	cellPx         = 64                   // engine cell size in native pixels
	worldCellsX    = 512                  // cells horizontally per region
	worldCellsY    = 1024                 // cells vertically per region
	worldXPx       = worldCellsX * cellPx // 32768 native world width
	worldYPx       = worldCellsY * cellPx // 65536 native world height
)

// sprite is a decoded object image.
type sprite struct {
	img *ebiten.Image
}

// objectInst is one placed object in the world.
type objectInst struct {
	using         bool   // guard against a transform recursively using its own placement
	storyIndex    uint32 // placement ID + 1 survives changes of catalogue class
	ordinal       int    // placement order before sorting
	pickup, taken bool
	X, Y, ObjID   int
	Layer         int
	// AnimationIndex selects an APacked world-object animation; -1 means the
	// catalogue entry has no animation.
	AnimationIndex int32
	AnimationFrame int
	SpriteW        int
	SpriteH        int
	// Elev is the precomputed Y offset.
	// For most objects Elev = Layer (the engine's cumulative pixel elevation
	// per FUN_005830c0).
	// For walls (SBLightBlocker), Elev = 0, walls render at top-left regardless
	// of layer.
	Elev int

	// State comes from objects.x<n> when the placement owns a live record.
	state          objects.State
	Interactive    bool
	breakable      bool
	ToggleCollider bool
	Open           bool
	contents       *objects.Contents
	ColliderIdx    int
	landing        *image.Point // same-map teleport bound to this placement, not the sprite
}

func (in *objectInst) locked() bool { return in.state.Flags&objects.SLocked != 0 }

func (in *objectInst) hidden() bool { return in.taken || in.state.Flags&objects.SInvisible != 0 }

func (in *objectInst) transforms() bool { return in.state.Flags&objects.STransforms != 0 }

// collider is one object's stamp into the walkability grid (its cube
// rectangle + current mask, kept so state changes can re-rasterize:
// the engine's remove+add on CObject::Use) plus a world-space box for
// interaction reach queries.
type collider struct {
	cube collision.Cube
	box  aabb
}

// floorCell is a populated world cell with non-default floor data.
type floorCell struct {
	CellX, CellY uint16
	FloorID      int16
	OverlayID    int16
}

// aabb is an axis-aligned blocker box in world pixels.
// Used for player-wall collision queries.
// X/Y is the top-left.
type aabb struct {
	X, Y, W, H int
}
