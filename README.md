# OpenDivine

[![CI](https://github.com/vvoland/opendivine/actions/workflows/ci.yaml/badge.svg)](https://github.com/vvoland/opendivine/actions/workflows/ci.yaml)
[![Matrix](https://img.shields.io/badge/matrix-%23opendivine-0dbd8b?logo=matrix)](https://matrix.to/#/!yvmXJIsXKstaHvttsE:matrix.org)

A Go reimplementation of **Divine Divinity** (Larian Studios, 2002).

> [!WARNING]
> OpenDivine is not fully playable yet. You can explore the world, but the full gameplay loop is still under development.

Explore the world, talk to NPCs, follow early quests and equip items.
You can break containers in combat mode, but fighting enemies isn't implemented yet.

See [`STATUS.md`](STATUS.md) for the feature checklist.

It reimplements the engine, not the content: **you need a copy of the game** to run OpenDivine off it.

Divine Divinity is still sold by Larian on Steam and GOG. If you don't have one already, you can buy it:

- https://www.gog.com/en/game/divine_divinity
- https://store.steampowered.com/app/214170/Divine_Divinity/

## Why?

Divine Divinity is a great game and it deserves to be playable forever.

## Running it

Requires Go and a copy of Divine Divinity installed on disk.

You can either install from source with Go or download a prebuilt binary from the project's [GitHub Releases](https://github.com/vvoland/opendivine/releases).

```sh
# Install
go install grono.dev/opendivine@latest

# Run
opendivine
```

OpenDivine looks for `OPENDIVINE_GAMEDATA`, then `./gamedata`, then Steam and GOG installations.
It checks Steam’s additional library folders, Flatpak Steam on Linux, and the registered Steam and GOG paths on Windows.
If detection fails, pass the folder containing `div.exe`, `main` and `static`:

```sh
opendivine -gamedata "/path/to/Divine Divinity"
```

An explicit `-gamedata` path overrides automatic detection.

Choose **New Game** and click a hero or use Left/Right to select one.
Use Up/Down to cycle portraits, type to replace the default name, and use the bottom arrows to set difficulty.
Press Enter to start or Esc to return to the menu.

Walking reveals the map around the hero.
Hold **Shift** to run or press **R** to toggle running.
Press **C** or click the combat button to draw or put away equipped weapons.
Click a candle or torch to extinguish or relight it.
Click an unlocked container to inspect its contents and click a stack to take it.
In combat mode, click a breakable object to strike it.
Some objects take several hits to break.
Use **I** for inventory, **B** for equipment, **T** for character stats and **Q** for the journal.
Inventory and character panels leave the world running; **Space** pauses it.
These shortcuts use the installed `keylist.txt` defaults except for Shift, an OpenDivine shortcut.
Explored ground stays visible when you return to a map during the same session.
Press **F6** to hide or show the fog of war without resetting exploration.

Use `-skipmenu` to start directly in the world.
For direct starts and screenshots, `-class` accepts `surm`, `surf`, `warm`, `warf`, `wizm`, or `wizf`.
Other useful flags: `-posx`, `-posy`, `-zoom`, `-region`.

### Development shell

On Linux with Docker, Make, and Go installed, run `make shell` for a development shell with persistent Go caches and available graphics, audio, and game data forwarded.

You can then run the game simply by executing `go run .` in it.

## Showcase


<img src="https://github.com/user-attachments/assets/65821801-59ae-41fb-85d5-7e1debde13e9" />

## Reverse engineering

The majority of the reverse engineering and assembly analysis was performed by Claude Opus 4.7 (Anthropic).

The copy of the game used was from Steam; `div.exe` SHA256 `cd9f7a07c7a605c21052b3517346c7a63083063fb491276a3e4c9836c9b42a67`.

## Goals

- Gameplay parity good enough to play the whole game.

## Non-goals

- Bug-for-bug parity where the engine bug is just a bug.
- Redistributing any of Larian's original assets.

## License

GPL-3.0-only.
Original game assets remain the property of Larian Studios.
