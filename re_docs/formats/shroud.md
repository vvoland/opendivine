# `shroud.tmp` / `shroud.x<n>` — fog of war

The exploration **shroud** (fog of war): a per-cell map of how much of
the world the player has uncovered. `shroud.tmp` is the active buffer;
`dynamic\shroud.x<n>` is the per-map persisted copy. The runtime
updater is logged as `"DBG Update Shroud"`, and a debug toggle
(`"no fog"`, *"disables fog rendering"*) turns it off.

Not to be confused with **object visibility** (`sb_invisible`,
`"make object invisible for agent"`, `"set object $ visibility #"`),
which hides individual objects/NPCs — a separate system from the
terrain shroud.

## Layout

```text
+0x00   u8    version (= 1)
+0x01   u8    level[width × height]      — one byte per grid point
```

The shipped `shroud.tmp` is **525826** bytes = `1 + 513 × 1025`. The
grid is the **cell-corner grid**: `(512+1) × (1024+1)` = one point per
corner of the `512 × 1024` world cell grid (see
`internal/game/types.go`). So `1 + 513×1025 = 525826` checks out
exactly. (A `512 × 1027` reading with a 2-byte header also factors;
the single `version = 1` byte favours `513 × 1025`.)

## Shroud levels

Each byte is a shroud/fog level. Observed values and frequencies across
the shipped buffer:

| Value | Count | Meaning |
|---|---:|---|
| `0xbf` | 383 944 | unexplored (the default fill — most of the map) |
| `0x2f` | 123 639 | fully revealed |
| `0xff` | 9 170 | fog gradient |
| `0x3f` | 8 816 | fog gradient |
| `0x7f` | 256 | fog gradient |

Those labels describe the **stored sample**, whose low nibble is always `0xf`, not the live renderer format.
`0x53f190` / `0x53f260` move region bits between the high and low parts.
In `slash1.dll` the **low nibble is runtime darkness** (0 = clear); bit 4 prevents local clearing.

## Hero reveal on every update

[@ermerp](https://github.com/ermerp) traced the sight-based reveal and gradual fade in [Rivellon Renewed](https://github.com/ermerp/rivellon-renewed/blob/main/docs/re/minimap-shroud.md) and [reported in-game observations](https://github.com/vvoland/opendivine/issues/25) confirming that the shroud edge moves with the hero's sight.

Alongside the region flood below, `0x441a40` calls shroud layer method `+0xd4` with `(x, y, 0, 0, s)` where `s` is current sight (`CStats+0x20`).
It skips non-hero agents and scripted camera moves (`0x64d9a4`, `0x64d9a8`, `0x650c30`, `0x650c34`).

In `slash1.dll`, `0x1001d450` → `0x1000be70` updates the `0x201 × 0x401` byte grid at `+0x4054` (64 world units per cell; layer getter `+0xdc`).
The footprint is an octagon: half-extent `s/2 − s/6` with each division truncated separately, full width through `s/6` rows either side of center, then one cell narrower on each side per row.
Sight 14 gives `7 − 2 = 5` cells, or 320 px.
Each call reduces darkness by one toward zero unless bit 4 is set, so the edge fades in even without changing region.

## Reveal logic — region flood (`FUN_0053f810` / `FUN_0053f780`)

Each tick `FUN_0053f810` walks the live agents (`CAgentManager [0x658d50]`) and, per
agent, `FUN_0053f780` resolves which **region** the agent currently stands
in via the point→region lookup `FUN_0058d620` (region table `[0x751628]`,
16-byte records) and caches it in the agent's shroud-state `+0x04`. **Only
when that region changes** does this pass run the flood: `FUN_0053f2b0` walks the new
region's bounding box and, for each cell inside the region polygon
(`FUN_004ff040` point-in-region test), updates that cell's shroud flags (`or byte[cell], 0x9f` / `and …, 0xef`).

Neither pass calls the per-cell raycast (`FUN_0056fbc0`) used by [combat perception](../npc-ai.md).
The [line of sight config keywords](config.md) do not control shroud updates.

## Related

- `region.007` is the `ShroudV1.0` region table
  ([`region.md`](region.md)) — areas with special shroud behaviour
  (e.g. always-revealed or never-revealed zones).

## Status

- Layout ✅ — `u8 version` + a `513 × 1025` (cell-corner) byte grid;
  size `1 + 513×1025 = 525826` verified.
- Update logic — region-change flood plus gradual, sight-sized hero reveal.
  `"DBG Update Shroud"` (`FUN_00489cf0`) is just a debug buffer dump.
- Reveal byte op 🟡 (mechanism located) — `FUN_0053f2b0` computes the
  region bbox (`fcn.004ff060`), converts its corners to **64-cell block
  coords** (the four `cdq; and edx,0x3f; add eax,edx; sar eax,6` blocks at
  `0x53f2f6…0x53f334` are the standard **signed ÷64**, *not* a dispatch —
  correcting an earlier misread), then walks the bbox cells, **point-in-
  region tests** each (`fcn.004ff040`, the `call edx` at `0x53f346`), and on
  a cell inside applies the byte write: `and byte [cell], 0xef` (`0x53f3c8`,
  clears bit 4) on one branch and `or byte [cell], 0x9f` (`0x53f3cd`, sets
  bits `7,4,3,2,1,0` → low nibble forced to `0xf`) at the merge. The exact
  two-level→byte mapping (these two ops do not by themselves reproduce the
  observed `0xbf → 0x2f`, which clears `0x90`) is the remaining detail; the
  flood structure (bbox → ÷64 block coords → point-in-region → byte op) is
  pinned.
