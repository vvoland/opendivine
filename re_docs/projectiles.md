# Projectiles

Arrows, bolts, thrown objects and bolt-like spell effects fly as
**projectiles** (`.\WEAPON\projectile.cpp`, `.\WEAPON\projectilelist.cpp`,
`.\WEAPON\arrows.cpp`). They are tracked in a versioned list
(`ProjectilesV0.935`, debug `"Amount of projectiles %d"`).

## Basic arrow flight and collision

**Damage is rolled at fire time, but applied to the agent hit in flight.**
Do not confuse `CProjectile*` with the visual `CPVAppAnimation` below.
See [combat](combat.md) for the damage calculation and [ermerp's projectile trace](https://github.com/ermerp/rivellon-renewed/blob/main/docs/re/projectiles.md) for the path and collision tests.

1. `0x418e70` rolls damage (weapon dice `0x55a530` + Accuracy for the hero) and schedules the shot with damage in parameter 0.
   At release `0x415740` samples both positions without leading the target.
   Dispatcher `0x55f580` (table `0x748b00[28]`) selects the basic arrow spawner `0x564d50`: projectile `+0x10` = damage, `+0x14` = mode, `+0x3c` = on-hit callback `0x564220`.
2. The linear path setup `0x564a80` (cdecl: start `a,h,c`, end `a,h,c`, out path, out lifetime, speed) advances at constant speed toward the release-time aim point.
   `0x4f7b40` maps world coordinates to `a = x + y − 0x10000`, `c = 2 × (0x10000 − y)` with height `h` unchanged; `0x4f7b70` is the inverse.
   Lifetime is **`1024.0 / speed` ticks**, independent of target distance (`1024.0` at `0x61d8a0`).
   17 of 18 callers, including the basic arrow, pass `32.0` (`0x61537c`): 32 ticks, 1024 path units, about 32 tiles across the screen or 14 vertically.
   `0x567fa0` passes `4.0` (256 ticks; projectile type unknown).
3. Each tick the flight list (`[0x748b94]`, update `0x563ec0`, vt+0x10) checks collision (`0x561660`, vt+0x14) in the 2×2 cells around the arrow.
   In occupied cells take the first agent hostile to the shooter's alignment (`0x4380a0`), alive (`+0x220 & 0x100` clear) and standing in that cell (`+0x27c`/`+0x280`).
   If that agent is the shooter, stop searching without a hit.
4. On hit, `0x564220` passes the carried damage to the struck agent's `vt+0x28` (`0x417b40`, nonzero mode) or `vt+0x24` (`0x417550`, mode 0) at `0x5642f4–0x564315`.
   Splitting arrows use the arrival callback pair at `+0x48` (`0x569ac0`); poisoned/elemental procs go via `0x4c6500`.

An intervening enemy can take the hit, a moving target can evade it, and even a shot allowed by [bow range](fight-controllers.md#ranged-attack-range) cannot reach beyond the path budget.

## Appearance animation (`CPVAppAnimation`)

`FUN_00562e90` builds a **precomputed trajectory** with points in both world and iso-projected screen coordinates so the flight can be drawn without re-projecting every frame:

```text
CPVAppAnimation (partial, from the constructor):
    +0x0c / +0x14 / +0x18   owner / type / source ids
    +0x20,+0x24             point A   (computed +0x20 ← transform(+0x24))
    +0x28,+0x2c             point B
    +0x30,+0x34             point C
    +0x38,+0x3c             point D
    +0x40,+0x44             point E / destination end point
    +0x48 (byte)            state flag
    +0x50                   sprite / image handle
    +0x54                   flight progress / timing counter
    +0x5c, +0x60            per-frame velocity (X / Y step), added each tick
```

The class is **`CPVAppAnimation`** (vtable `0x61d690`), with a 4-slot
vtable: slot 0 dtor, **slot 1 `FUN_005630F0` the per-frame advance**,
slot 2 `FUN_005634A0` **save/serialize** (it `fwrite`s `+0x14`,`+0x18`,
`+0x1c`,`+0x24`,`+0x2c`,`+0x34`,`+0x44`,`+0x48`,`+0x4c` — the live-state
field set), and slot 3 `FUN_00563560` its **load/deserialize** twin (reads
the same fields back via `FUN_005e5cc4` and re-projects the world coords
through `FUN_004e84e0`/`FUN_004e78d0` into `+0x24`/`+0x28`). So the four
virtuals are **dtor / per-frame flight / Save / Load** — there is **no
impact or damage virtual**.

### Per-frame animation (`FUN_005630F0`)

Each tick the animation **steps its screen position by a constant
velocity** — `x += [+0x5c]`, `y += [+0x60]` — i.e. straight-line motion at
a fixed per-frame delta (no gravity term on the basic path; the arc
variant precomputes its curved point list up front instead). It
interpolates the cached trajectory points to a pixel position (the
`__ftol` helper `FUN_005E5D40`), ticks the sprite-playback object at
`+0x50` (a ~0xa8-byte object constructed by `FUN_005465D0` — the *ctor*,
not the advance), and bumps the `+0x54` progress counter. It then
**bounds-checks against the 640×480 screen** (`[0x64d9b8]` = 640,
`[0x64d9bc]` = 480): the animation expires off screen or at its destination `+0x40`.
This is not the arrow collision routine.

Each coordinate pair is produced by the engine's world↔iso transform
helpers `FUN_004e84e0` and `FUN_004e78d0` (the same projection used by
sprite placement): the constructor feeds a world value through them and
caches the projected result in the adjacent slot. The sprite is
acquired via `FUN_004fa4b0` / `FUN_00546ff0`.

### Animation spawners

The following functions in `projectilelist.cpp` call the animation constructor `FUN_00562e90`:

```text
FUN_005681e0, FUN_00568750, FUN_00568a30, FUN_00568d30  → FUN_00562e90
```

These correspond to the different launch kinds (straight arrow vs arc
vs thrown, etc.). The Warrior Ranger skills
([`skills-magic.md`](skills-magic.md): Explosive/Frost/Piercing/
Poisoned/Splitting arrows) modify which spawner/parameters are used.

## Citations

```text
div.exe:0x00562e90   FUN_00562e90   projectile constructor — builds the dual-coordinate trajectory.
div.exe:0x00563560   FUN_00563560   slot 3 — load/deserialize (twin of slot-2 Save).
div.exe:0x004e84e0   FUN_004e84e0   world↔iso transform (one axis).
div.exe:0x004e78d0   FUN_004e78d0   world↔iso transform (other axis).
div.exe:0x005681e0   FUN_005681e0   a projectile spawner (projectilelist.cpp; + 0x568750/0x568a30/0x568d30).
div.exe:0x0061d690   vtable.CPVAppAnimation   projectile object vtable (4 slots).
div.exe:0x005630f0   FUN_005630f0   slot 1 — per-frame flight advance (x+=[+0x5c], y+=[+0x60]).
div.exe:0x005634a0   FUN_005634a0   slot 2 — save/serialize.
div.exe:0x005465d0   FUN_005465d0   sprite-playback object ctor (~0xa8 B, zero/sentinel init) — NOT a per-frame advance.
```

## Status

- `CProjectile` ✅ — the [savegame reader](formats/savegame.md) allocates `0x184` bytes (constructor `0x563af0`, vtable `0x61d6a8`).
  This is not the size or field layout of `CPVAppAnimation`.
- Dual-coordinate trajectory ✅ — constructor caches `transform(world)`
  via `FUN_004e84e0`/`FUN_004e78d0` next to each world point.
- Type-specific spawners ✅ — four+ spawners in `projectilelist.cpp`
  feed the shared constructor.
- Per-frame flight step ✅ — `CPVAppAnimation` slot 1 (`FUN_005630F0`)
  advances the screen position by a constant per-frame velocity
  (`x+=[+0x5c]`, `y+=[+0x60]`), interpolates the cached trajectory
  (`__ftol`), advances the sprite (`+0x50`), bumps the `+0x54` progress
  counter, and expires when it leaves the 640×480 screen. Straight-line
  motion, no gravity (the arc variant precomputes its curve).
- Velocity / progress fields ✅ — `+0x5c`/`+0x60` = per-frame X/Y step,
  `+0x54` = flight progress, `+0x40` = destination.
- Hit detection & damage ✅ — `CProjectile*` carries the roll from `0x418e70` to impact (`0x561660` → `0x564220`); only `CPVAppAnimation` is visual-only.
- Save/Load ✅ — slot 2 (`0x5634a0`) `fwrite`s the live fields; slot 3
  (`0x563560`) reads them back and re-projects the world coords (corrects
  the earlier "arc re-init" label — it is the deserialize twin).
