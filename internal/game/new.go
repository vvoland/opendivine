// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"fmt"
	"log"
	"os"
	"slices"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"grono.dev/opendivine/internal/game/character"
	"grono.dev/opendivine/pkg/assets/agentclass"
	"grono.dev/opendivine/pkg/assets/assetid"
	"grono.dev/opendivine/pkg/assets/collide"
	"grono.dev/opendivine/pkg/assets/nsound"
	"grono.dev/opendivine/pkg/assets/objects"
)

func selectedOrigin(cfg Config) (*agentclass.Origin, error) {
	// Direct starts and screenshots don't need the selection tables.
	if cfg.HeroName == "" && cfg.Portrait == 0 {
		return nil, nil
	}

	origins := agentclass.Origins()

	i := slices.IndexFunc(origins, func(o agentclass.Origin) bool { return o.Class == cfg.Class })
	if i < 0 {
		return nil, fmt.Errorf("unknown hero class %q", cfg.Class)
	}

	origin := &origins[i]
	if !slices.Contains(origin.Portraits, cfg.Portrait) {
		return nil, fmt.Errorf("invalid portrait %d for %q", cfg.Portrait, cfg.Class)
	}

	name := strings.TrimSpace(cfg.HeroName)
	if name == "" || len(name) > heroNameLimit {
		return nil, fmt.Errorf("hero name must be 1 to %d bytes", heroNameLimit)
	}

	if cfg.Difficulty < difficultyEasy || cfg.Difficulty > difficultyHard {
		return nil, fmt.Errorf("invalid difficulty %d", cfg.Difficulty)
	}

	origin.Stats.Name = name

	return origin, nil
}

func New(cfg Config) (*Game, error) {
	return newGame(cfg, nil)
}

func newGame(cfg Config, saved *saveGame) (*Game, error) {
	origin, err := selectedOrigin(cfg)
	if err != nil {
		return nil, err
	}

	g := &Game{
		cfg:          cfg,
		controls:     loadControls(cfg.GamedataDir),
		gameDir:      cfg.GamedataDir,
		region:       cfg.Region,
		difficulty:   cfg.Difficulty,
		floorTiles:   map[int16]*ebiten.Image{},
		objSprites:   map[int]*sprite{},
		shrouds:      map[int]*shroud{},
		zoom:         cfg.Zoom,
		camX:         cfg.PosX,
		camY:         cfg.PosY,
		cameraFollow: true,
		winW:         cfg.WindowW,
		winH:         cfg.WindowH,
		showFloors:   true,
		showObjects:  true,
		shotPath:     cfg.Screenshot,
	}

	g.shroudRenderer, err = newShroudRenderer()
	if err != nil {
		return nil, fmt.Errorf("shroud shader: %w", err)
	}

	g.highlightShader, err = ebiten.NewShader(highlightSource)
	if err != nil {
		return nil, fmt.Errorf("highlight shader: %w", err)
	}

	fr, err := openImagelist(cfg.GamedataDir, assetid.Floors)
	if err != nil {
		return nil, fmt.Errorf("imagelist %d: %w", assetid.Floors, err)
	}

	g.floorReader = fr

	or, err := openImagelist(cfg.GamedataDir, assetid.Objects)
	if err != nil {
		return nil, fmt.Errorf("imagelist %d: %w", assetid.Objects, err)
	}

	g.objReader = or

	if animations, err := openAnimations(cfg.GamedataDir, assetid.ObjectAnimations); err != nil {
		log.Printf("object animations: %v (animated objects will use their static sprite)", err)
	} else {
		g.objectAnimations = animations
	}

	cf, err := os.Open(cfg.GamedataDir + "/static/objects.000")
	if err != nil {
		return nil, fmt.Errorf("open objects.000: %w", err)
	}

	g.catalog, err = objects.Decode(cf)
	cf.Close()

	if err != nil {
		return nil, fmt.Errorf("decode objects.000: %w", err)
	}

	global, err := os.Open(cfg.GamedataDir + "/dat/global.cmp")
	if err == nil {
		g.steps, err = nsound.ReadSteps(global)
		if err != nil {
			log.Printf("footsteps: %v", err)
		}

		g.bag.gear, err = g.catalog.ReadEquipment(global)
		global.Close()
	}

	if err != nil {
		log.Printf("equipment unavailable: %v", err)
	}

	gen, err := os.ReadFile(itemGeneratorPath(cfg.GamedataDir))
	if err == nil {
		g.bag.rules, err = objects.DurabilityRules(gen)
	}

	if err != nil {
		log.Printf("item generation unavailable: %v", err)
	}

	// Collide.0, per-sprite cube records aligned with imagelist 0.
	// Used for player-wall collision; non-blocking on failure (player
	// just walks through walls if the file is missing).
	colf, err := os.Open(cfg.GamedataDir + "/static/imagelists/Collide.0")
	if err == nil {
		g.collide0, err = collide.Decode(colf)
		colf.Close()

		if err != nil {
			log.Printf("collide.0 decode: %v", err)

			g.collide0 = nil
		}
	} else {
		log.Printf("collide.0 open: %v", err)
	}

	// All 5 variants, the composer picks which .key group to use
	// from each based on the character's anim slot and equipment.
	player, err := character.Load(cfg.GamedataDir, cfg.Class, "A", "B", "C", "D", "E")
	if err != nil {
		if origin != nil {
			return nil, err
		}

		log.Printf("player load: %v", err)

		player = &character.Character{Dir: 2}
	}

	if origin != nil {
		player.Startup = &origin.Stats
		player.StartingSkills = origin.Skills
		player.Portrait = cfg.Portrait
	}

	player.X = cfg.PosX
	player.Y = cfg.PosY
	// AnimSlot 0 = engine cVar4='B' = stand idle (breathing).
	// Slot 11 ('G') is a move-style anim and slot 2 ('Q') is punch.
	player.AnimSlot = 0

	// Debug overrides. -1 means "not set" by convention; these flags
	// are debug-only so the negative-sentinel ambiguity is fine.
	if cfg.Dir >= 0 && cfg.Dir < 8 {
		player.Dir = cfg.Dir
		player.PinAnim = true
	}

	if cfg.WalkFrame >= 0 {
		player.AnimSlot = 1
		player.AnimIdx = cfg.WalkFrame
		player.PinAnim = true
	}

	if cfg.Slot >= 0 {
		player.ForceSlot = cfg.Slot
	}

	g.player = player
	if s := player.Startup; s != nil {
		// The startup template has zero current stamina. Start full like the
		// creator; restoreWorld applies any saved expenditure afterward.
		s.Stamina = s.MaxStamina
	}
	// World item tooltips use the inventory fonts before any plate opens.
	ui, err := loadPlateAssets(g.gameDir)
	if err != nil {
		return nil, err
	}

	art := new(sheetArt)
	if err := art.load(g.gameDir, ui); err != nil {
		return nil, fmt.Errorf("load inventory artwork: %w", err)
	}

	g.bag.art = art
	g.healing.ui = ui

	if g.hud, err = loadHUD(ui, art.labels); err != nil {
		return nil, fmt.Errorf("load HUD: %w", err)
	}

	for _, n := range []int{dungeonRegionTable, shroudRegionTable} {
		if err := g.loadNamedRegion(n); err != nil {
			log.Printf("shroud: %v", err)
		}
	}

	if g.talk, err = loadConversation(cfg.GamedataDir, ui); err != nil {
		return nil, fmt.Errorf("load dialogue: %w", err)
	}

	g.talk.OnClose = g.endConversation
	g.talk.EventChanged = g.dialogEventChanged
	g.talk.entries.Call = g.storyCall
	g.talk.entries.Query = g.storyQuery
	g.talk.entries.Live["InRegion"] = g.inRegionFacts
	g.talk.entries.Live["Sees"] = g.sightFacts

	if saved != nil {
		if err := g.restoreWorld(saved); err != nil {
			return nil, err
		}
	}

	if err := g.loadRegion(cfg.Region); err != nil {
		return nil, err
	}

	if g.npcs, err = loadNPCs(cfg.GamedataDir, &g.heroScript); err != nil {
		log.Printf("NPCs: %v", err)
	} else {
		g.heroScript.actor = g.player
		g.heroSight = g.heroScript.data.Sight
	}

	if g.locations, err = readLocations(cfg.GamedataDir); err != nil {
		log.Printf("NPC locations: %v", err)
	}

	if err := g.loadNamedRegion(0); err != nil {
		log.Printf("greeting regions: %v", err)
	}

	g.bindScenes()
	g.loadSpeech()

	if err := g.loadJournal(cfg.GamedataDir, ui); err != nil {
		return nil, fmt.Errorf("load journal: %w", err)
	}

	g.bindInventory()

	if saved != nil {
		if err := g.restoreScenes(saved); err != nil {
			return nil, err
		}

		if err := g.restoreJournal(saved); err != nil {
			return nil, err
		}
	}

	// The shell can draw the world before its first update.
	g.updateRoofs()
	g.updateShroud()

	return g, nil
}
