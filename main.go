// SPDX-License-Identifier: GPL-3.0-only

// Command-line entry point for OpenDivine. Parses flags and hands
// off to internal/game; the actual asset loading, sprite composition,
// depth-sort, input handling, and render pipeline live in
// package game.
//
// Controls:
//
//	WASD / arrow keys  pan / move
//	Left click         walk to clicked point
//	Mouse wheel        zoom in/out
//	R                  toggle always run
//	Shift              hold to run
//	F6                 toggle fog of war
//	F7 / F8            toggle floor / object render
//	F9                 toggle camera follow
//	F10                toggle collider (walkability) overlay
//	F12                save screenshot
//	Esc                quit
package main

import (
	"errors"
	"flag"
	"log"
	"os"

	"grono.dev/opendivine/internal/game"
	"grono.dev/opendivine/internal/game/gamedata"
	"grono.dev/opendivine/internal/game/mainmenu"
)

func main() {
	var cfg game.Config

	flag.StringVar(&cfg.GamedataDir, "gamedata", "",
		"Divine Divinity install root (auto-detected if blank: env, ./gamedata, then common Steam/GOG paths)")
	flag.IntVar(&cfg.Region, "region", 0, "world partition (0..4; defaults to the hero's spawn)")
	flag.Float64Var(&cfg.Zoom, "zoom", 1.5, "initial zoom (1.0 = native 1:1)")
	flag.Float64Var(&cfg.PosX, "posx", 0, "initial player X in world pixels (defaults to the hero's spawn)")
	flag.Float64Var(&cfg.PosY, "posy", 0, "initial player Y in world pixels (defaults to the hero's spawn)")
	flag.StringVar(&cfg.Class, "class", "wizf", "hero class for -skipmenu or -screenshot: surm/surf/warm/warf/wizm/wizf")
	flag.IntVar(&cfg.WindowW, "w", 1280, "window width")
	flag.IntVar(&cfg.WindowH, "h", 720, "window height")
	flag.StringVar(&cfg.Screenshot, "screenshot", "",
		"if set, render one frame, save PNG to this path, and exit")
	flag.IntVar(&cfg.Dir, "dir", -1, "force player Dir 0..7 (debug; -1 = no override)")
	flag.IntVar(&cfg.WalkFrame, "walk", -1, "force walk anim (slot 1) at AnimIdx N (debug; -1 = no override)")
	flag.IntVar(&cfg.Slot, "slot", -1,
		"force AnimSlot (debug; -1 = no override); 0=B, 1=A walk, 2=Q punch, 3=D, 4=E, 5=F, 6=H, 7=P, 11=G, 12=C run, 13=Z, 16=J, 17=M/K, 18=U")
	flag.BoolVar(&cfg.SkipMenu, "skipmenu", false,
		"skip the main menu and boot straight into the world")
	flag.StringVar(&cfg.MenuMusic, "Title", "",
		"force a specific music.dat label for menu playback (e.g. \"1\", \"forest\"); empty = first menu track")
	flag.Parse()

	resolved, err := gamedata.Resolve(cfg.GamedataDir)
	if err != nil {
		log.Printf("gamedata: %v", err)

		if missing, ok := errors.AsType[*gamedata.NotFound](err); ok {
			if err := mainmenu.ShowMissingGame(missing); err != nil {
				log.Printf("show installation help: %v", err)
			}
		}

		os.Exit(1)
	}

	cfg.GamedataDir = resolved

	spawn, err := game.ReadSpawn(resolved)
	if err != nil {
		log.Printf("spawn: %v (using world centre)", err)
	}
	// An explicit zero is a valid override, not a request for the default.
	flag.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "region":
			spawn.Region = cfg.Region
		case "posx":
			spawn.X = cfg.PosX
		case "posy":
			spawn.Y = cfg.PosY
		}
	})

	cfg.Region, cfg.PosX, cfg.PosY = spawn.Region, spawn.X, spawn.Y

	if err := game.Run(cfg); err != nil {
		log.Fatal(err)
	}
}
