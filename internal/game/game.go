// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"github.com/hajimehoshi/ebiten/v2"

	"grono.dev/opendivine/internal/game/audio"
	"grono.dev/opendivine/internal/game/character"
	"grono.dev/opendivine/internal/game/collision"
	"grono.dev/opendivine/internal/game/mover"
	"grono.dev/opendivine/pkg/assets/agentclass"
	"grono.dev/opendivine/pkg/assets/apacked"
	"grono.dev/opendivine/pkg/assets/collide"
	"grono.dev/opendivine/pkg/assets/cpacked"
	"grono.dev/opendivine/pkg/assets/location"
	"grono.dev/opendivine/pkg/assets/nsound"
	"grono.dev/opendivine/pkg/assets/objects"
	"grono.dev/opendivine/pkg/assets/region"
)

type Game struct {
	cfg             Config
	changedDoors    map[placement]bool
	changedObjects  map[placement]objectChange
	saveNotice      string
	noticeTicks     int
	highlightTick   int
	highlightShader *ebiten.Shader
	controls        controls
	gameDir         string
	region          int
	difficulty      int

	floorTiles  map[int16]*ebiten.Image // lazily decoded floor tiles
	floorReader *cpacked.Reader
	objSprites  map[int]*sprite // lazily decoded object sprites
	hitMasks    map[int]*cpacked.Cell
	// objectAnimations is APackedi.1/APackedb.1, the animation table for
	// world objects such as torches. Its frames point back into imagelist 0.
	objectAnimations *apacked.File
	objReader        *cpacked.Reader
	catalog          *objects.Catalog // objects.000 (per-id SBFlags)
	collide0         *collide.File    // per-cat-id cube data for imagelist 0

	cells        []floorCell // all populated cells, sorted by (CellY, CellX)
	roofs        []buildingRoof
	rooms        []byte
	insts        []objectInst           // all placed objects, sorted by (Layer, Y)
	storyObjects map[uint32]*objectInst // by storyIndex, rebuilt after sorting
	effects      storyEffects
	boltGlow     *ebiten.Image
	colliders    []collider // per-object stamps into walkGrid + reach boxes
	// walkGrid: the engine's walkability cell grid; objects rasterize
	// their cubes into it and movers test cells by mask
	// (re_docs/formats/collide.md).
	walkGrid *collision.Grid
	// mover drives the player with the engine's leg-based stepper
	// (internal/game/mover); it is the source of truth for player
	// position and is rebuilt with the grid on each region load.
	mover *mover.Mover

	camX, camY float64 // world pixel at screen center
	zoom       float64 // output_pixel / world_pixel
	winW, winH int

	player       *character.Character
	playerFrame  *ebiten.Image
	destX, destY float64 // click-to-walk target (world px)
	hasDest      bool
	useRoute     *useRoute
	strike       *objectInst
	steering     bool // left button held from a ground press, not an interaction
	cameraFollow bool // true: camera locks to player; false: free pan
	alwaysRun    bool
	staminaSpent int // HUD points spent, not whole Constitution points

	shrouds        map[int]*shroud
	shroudRenderer *shroudRenderer
	hideShroud     bool   // F6 toggle
	showFloors     bool   // F7 toggle
	showObjects    bool   // F8 toggle
	showColliders  bool   // F10 toggle: walkability-grid overlay
	showRegions    bool   // F11 toggle: named-region polygons
	wantShot       bool   // F12: capture next frame to screenshot
	shotPath       string // -screenshot flag: write to this path then exit

	namedRegions       [8]*region.File
	namedRegionsLoaded bool
	music              *audio.RegionMusic
	playSound          func(nsound.Key)
	voicePlaying       func() bool
	steps              map[int16]nsound.Steps
	talk               conversation
	healing            healingService
	counters           map[string]int
	timers             []storyTimer
	journal            journal
	bag                inventory
	hud                *hud
	showDebug          bool
	npcs               map[int][]npc // placed actors by world
	heroSight          int
	heroScript         npc
	scenes             []exitScene
	cutaway            *exitScene
	speeches           map[string][]agentclass.Speech
	locations          *location.File // script operands index the story table
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	g.winW, g.winH = outsideWidth, outsideHeight
	return outsideWidth, outsideHeight
}

// Double the interface only when the full default viewport still fits.
func uiScale(w, h int) float64 {
	switch {
	case w >= 4*defaultWindowW && h >= 4*defaultWindowH:
		return 4
	case w >= 2*defaultWindowW && h >= 2*defaultWindowH:
		return 2
	default:
		return 1
	}
}
