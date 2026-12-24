# `shroud.tmp` / `shroud.x<n>` — fog of war

The shroud stores terrain exploration, not [agent visibility](../npc-ai.md#single-target-sight-tests).
The original keeps per-map `shroud.x<n>` files and an active `shroud.tmp` buffer.
OpenDivine loads `main/startup/shroud.x<n>` on first visit and retains each map's grid in memory for the session.
F6 hides the overlay without stopping exploration.

## Layout

```text
+0x00   u8    mask state (0 in all five startup files, 1 in the sampled shroud.tmp)
+0x01   u8    grid[1025][513]   // row-major, 64 world units per cell
```

All six files checked have `1 + 513 × 1025 = 525826` bytes.
The grid includes the extra row and column of cell corners.
`0x53f1e0` divides both coordinates by 64, bounds-checks them against 512 and 1024 inclusive and tests the low five bits at `y * 513 + x`.
The leading byte is **not a constant version 1**.

- `0x0f`: darkness (0 clear, 15 fully dark).
- `0x10`: prevent local reveal.
- `0x20`: was dark before masking (one bit, not the previous fade level).
- `0x40`: was protected before masking.
- `0x80`: temporarily masked; restore the previous state when changing regions.

The shipped startup grids contain only `0x0f` and `0x1f`.
For example, `shroud.x0` contains 507583 ordinary and 18242 protected corners, all dark.
The sampled `shroud.tmp` contains `0xbf`, `0x2f`, `0xff`, `0x3f` and `0x7f`.
All five have darkness 15: the high bits are **flags**, not a gradient.
For example, `0x2f` can fade under the hero's sight, whereas `0xbf` is temporarily hidden and protected.

## Region masking on transition

The game loads [dungeon and shroud polygons](region.md) into separate managers (`0x4a06ae` and `0x4a07a0`) and compares their counts at `0x4a07d9`.
Both tables have 90 records in this install.

1. `0x53f810` resolves the party leader's world position and calls `0x53f780`.
   `0x58d620` finds the first enabled (`+8 == 0`) polygon in the current world containing the point in **`region.005`** (`DungeonV1.0`, `[0x751628]`).
   The shroud processor caches the index at `+0x04`.
2. Use that **same index** in **`region.007`** (`ShroudV1.0`, `[0x75162c]`), falling back to the dungeon polygon if the index is missing.
   The detailed outline can be smaller than the trigger polygon.
3. When replacing a mask, `0x53f190` restores cells marked `0x80` in grid offsets `[0x20100, 0x80400)` (rows 256–1023).
   `0x40` restores protection and `0x20` restores darkness 15, otherwise darkness becomes 0.
   `0x53f260` snapshots the low five bits into the backup flags before applying the next mask.
4. `0x53f2b0` walks columns 0–511 of those rows and tests world corners `(64*x, 64*y)` against the outline.
   It uses the bounding box (`0x4ff060`) to reject points before the winding test (`0x4ff040`, **zero means inside**).
   Inside, `and 0xef` at `0x53f3c8` clears protection **without clearing darkness**.
   Outside, `or 0x9f` at `0x53f3cd` forces darkness and protection and marks the corner for restoration.
5. With no dungeon, world Y below `0x8000` selects the surface mask (`0x53f740`): `or 0x9f` on `[0x40200, 0x50280)` (rows 512–639, all 513 columns).
   Otherwise the engine restores the previous mask without imposing another one.

As a data check, applying the backup and dungeon mask operations to `shroud.x0` for `joram_cellar` (index 82) reproduces the sampled `shroud.tmp` throughout the affected rows.
Entering a dungeon **does not reveal it all at once**.

## Hero reveal on every update

[@ermerp](https://github.com/ermerp) traced the sight-based reveal and gradual fade in [Rivellon Renewed](https://github.com/ermerp/rivellon-renewed/blob/main/docs/re/minimap-shroud.md) and [reported in-game observations](https://github.com/vvoland/opendivine/issues/25) confirming that the shroud edge moves with the hero's sight.

`0x441a40` calls shroud layer method `+0xd4` with `(x, y, 0, 0, s)` where `s` is current sight (`CStats+0x20`).
It skips non-hero agents and scripted camera moves (`0x64d9a4`, `0x64d9a8`, `0x650c30`, `0x650c34`).

In `slash1.dll`, `0x1001d450` → `0x1000be70` updates the `0x201 × 0x401` byte grid at `+0x4054` (layer getter `+0xdc`).
The footprint is an octagon: half-extent `s/2 − s/6` with each division truncated separately, full width through `s/6` rows either side of center, then one cell narrower on each side per row.
Sight 14 gives `7 − 2 = 5` cells, or 320 px.
Each call reduces darkness by one toward zero unless bit 4 is set, so the edge fades in even without changing region.
Neither pass uses the [combat LOS raycast](../npc-ai.md) (`0x56fbc0`).
The [line of sight config keywords](config.md) do not control the shroud.

OpenDivine currently uses fixed sight 14 and clears the unprotected spawn footprint immediately on first visit.

## Direct3D 6 blending (`slash1.dll`)

`0x10025520` draws shroud tiles as **eight triangles per 64 × 64 tile**, not a bilinear texture lookup.
The normal fog path skips a tile if all four low nibbles are zero (`0x1002586b`).
Otherwise, name the four darkness levels `a,b` (top left/right), `c,d` (bottom left/right), each in `0..15`.
`0x1002597c`–`0x10025aae` assign the following vertex levels, with **integer division before conversion to alpha**:

```text
a           (a+b)/2          b
(a+c)/2     (a+b+c+d)/4      (b+d)/2
c           (c+d)/2          d
```

The draw at `0x10025abd` uses `D3DPT_TRIANGLEFAN` (6), vertex format `0x144` (XYZRHW, diffuse, one texture coordinate set) and ten vertices: center, top left, clockwise around the perimeter and top left again.
The vertex spacing is 32 px (`[0x1004e3b0]`, doubled at `0x10042950` for the far side).
The screen origin subtracts `0.5` (`[0x10046b38]` at `0x100258ad`) for D3D's integer pixel centers.
On a renderer sampling at half-integer pixel centers, use the unshifted tile origin.

`0x1000af22`–`0x1000af74` build the black diffuse-color table at `0x1004fed0`: `ARGB = (17 × level) << 24`.
Render states `0x13` / `0x14` select `SRCALPHA` / `INVSRCALPHA` (`0x10025681`–`0x10025697`, restored at `0x10025890`–`0x100258a5`).
Thus `RGBout = RGBscene × (1 − interpolatedLevel / 15)`, using planar interpolation within each triangle.
For example, one dark corner and three clear corners give center alpha `3 × 17 = 51`, not the bilinear `255 / 4`.
There is a separate forced-black path (`0x10025736`–`0x10025866`) when the tile record's `+0x0c` is nonzero; it selects zero for both blend factors rather than using the grid.

OpenDivine's `internal/game/shroud.kage` computes the normal fan directly from the four corner samples.
Within a quadrant, let `dx,dy` be the absolute distances from the center divided by 32.
The weights are `1 − max(dx,dy)` for the center, `abs(dx − dy)` for the nearest edge midpoint and `min(dx,dy)` for the nearest corner.
This describes the [Direct3D 6 plugin](../renderer-plugins.md), not a claim about other backends or device-specific framebuffer precision.
