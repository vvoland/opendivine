# Roadmap — implementing the full game

This engineering checklist tracks progress toward the full game.
Checked tasks cover the scope stated, not necessarily every use of a system in the campaign.
See [STATUS.md](STATUS.md) for what you can play today.

## 0. Simulation foundation

- [ ] World clock — [world-clock](re_docs/world-clock.md)
  - [ ] `CClock`: tick counter, hour/day derivation (2880 ticks/hour, 72 s)
  - [ ] hour-change notification consumers can subscribe to
  - [ ] debug readout (hour/day)
- [ ] Message bus — [messages](re_docs/messages.md)
  - [ ] typed command queue + per-tick dispatch in the engine's update order
  - [ ] route player input (move/use) through it
- [ ] Engine-faithful collision — [formats/collide](re_docs/formats/collide.md)
  - [x] walkability cell grid: cube rasterization (inclusive rect stamp, masks from the object flags word, blocker refcount) — the engine has no per-move geometric test
  - [x] cell-granular mover blocking by mask; doors re-rasterize on use
  - [x] `fcn.0056f3c0` walkability: DIR16 destination + corner/pass-through chains (cell-space test, `internal/game/collision`)
  - [x] the 80-unit climb gate in walkability, fed by the loaded height bytes
  - [x] the 16-direction greedy leg stepper for the player: discrete occupancy cell + interpolated sprite, blocked-leg re-aim slide (`internal/game/mover`)
  - [x] commit scripted NPC movement one checked leg at a time; stop when blocked and recheck the route between legs
  - [ ] pin the player-path mask (steppers use 0x13; we add the closed-door bit so closed doors block, unverified against the engine)
- [ ] Pathfinding — [pathfinding](re_docs/pathfinding.md)
  - [x] share the 32-pixel walkability grid, corner checks and climb gate between movement and route planning
  - [x] fixed story walks: try a compact straight line, then bidirectional A* with 16 direction costs (`internal/game/npc_route.go`)
  - [x] find a reachable position for pickups and supported object interactions (`internal/game/pickup.go`)
  - [ ] click-to-walk uses the planner (replace straight-line + wall slide)
  - [ ] verify reach and line-of-attack checks for general interactions and combat
- [ ] Height map — [formats/world](re_docs/formats/world.md), [cell-grid](re_docs/cell-grid.md)
  - [x] load `height.x<n>`; per-cell height query
  - [x] terrain feeds collision: `loadRegion` → `Grid.LoadHeights`, the base height per cell, the climb bit derived from it (140,170 cells in region 0) and the map's own blockers (78,547) — the only walls no object record supplies
  - [ ] give the rasterizer the walk-on cubes' height: `region.go` builds every `collision.Cube` with `ZHeight`/`BaseZ` at 0, so a cube's climb byte is always 0 in game and only terrain can trip the gate. The collide record's `ZHeight` (i16[4]) is decoded and could be passed; `BaseZ` is the open half — [render-trace](re_docs/render-trace.md) gives `elevation = collide[catId].z_height + (layer & 0x3ff)` for a placed object, and `layer` is already decoded (`objectInst.Layer`), but that formula belongs to `0x0059fee0`'s elevation query, and that `0x0056d720` feeds the same sum into cell+6 when it stamps is not stated anywhere
  - [ ] terrain elevation feeds rendering (`screen_Y = worldY − byte7·4`, [render-trace](re_docs/render-trace.md))

## 1. World completeness

- [ ] Roofs — [formats/roofs](re_docs/formats/roofs.md)
  - [x] `roofs.dat` decoded (format work done)
  - [x] load and render roof overlays from `roofs.000`
  - [x] fade roofs using indoor cells and diagonal doorway boundaries, following the camera target during cutaways
  - [x] show the obscured hero through roofs and foreground objects without revealing the interior
  - [ ] depth-band cut lines (A/B lists) for correct sorting
  - [ ] replace the lower map 2 footprint fallback with the `dh_house` image test
- [ ] Day/night lighting — [lighting](re_docs/lighting.md)
  - [ ] gradsmal ramp load; CTwilight cursor (night 0 / day 320 / two 121-step ramps)
  - [ ] screen tint application
  - [ ] weather-dim and underground-night overrides
- [ ] Regions — [formats/region](re_docs/formats/region.md)
  - [x] load `region.00N` polygons and query them for music and shroud boundaries
  - [ ] general enter/leave events for named regions
- [x] Shroud (fog of war) — [formats/shroud](re_docs/formats/shroud.md)
  - [x] load `shroud.x<n>`, reveal explored ground and render the shroud
  - [x] apply surface and dungeon masks and restore explored ground on return within a session
- [ ] Audio — [formats/sound](re_docs/formats/sound.md), [sound-runtime](re_docs/sound-runtime.md)
  - [x] parse `music.dat` tracks, ambients and five lists per zone
  - [x] play menu and zone music, fade between tracks and keep shared tracks playing across boundaries
  - [ ] match the original playlist and silence timing (the current L0 pick is uniform; entry values set volume)
  - [ ] ambients: L3 day / L4 night by clock hour (night = h<5 or ≥23)
  - [x] resolve `nsound.dat` effects for footsteps, pickups, object use and interface controls
  - [x] play localized conversation and cutscene speech from `voice.cmp`
  - [ ] positional sound playback
  - [ ] EAX-style reverb regions (optional) — [formats/reverbs](re_docs/formats/reverbs.md)
- [ ] Minimap / automap — [formats/automap](re_docs/formats/automap.md)

## 2. The dynamic world (objects & items)

- [ ] Object instances — [formats/osi-static](re_docs/formats/osi-static.md)
  - [x] resolve `world.x<n>` placement handles to matching 28-byte `objects.x<n>` records
  - [x] use instance flags for closed, locked, invisible and broken objects
  - [x] read packed story IDs, container handles, quantities and trap links
  - [ ] handle `extfree.x<n>` and the remaining packed properties, including keys and transform targets
- [ ] Interaction v2 — [object-interaction](re_docs/object-interaction.md)
  - [x] animate doors and chests, update collision and play open/close sounds
  - [x] toggle lights and break destructible objects through their damage stages
  - [x] persist changed placements, door state and looted container slots in quicksaves
  - [x] highlight usable objects and support item labels, tooltips and label clicks
  - [ ] locks: `sb_locked` + key-in-inventory unlock (`sb_key` value)
  - [ ] levers → linked-target propagation
  - [ ] `sb_transforms`: use-A-on-B transform codes — `objects.dat` recipes
  - [ ] tile-based use-target resolution (replace sprite-rect click heuristic)
- [ ] Item instances — [items](re_docs/items.md)
  - [x] generate equipment condition and retain it across pickup, equipping and reload
  - [ ] load `items.000` (CItem entries, generated-stat blobs)
  - [ ] CItem runtime model (durability, identified, boosts, charms)
- [ ] Inventories — [inventory](re_docs/inventory.md)
  - [x] read container contents and 40-byte slots from `inv.i1` / `inv.b1`
  - [x] pick up world items, loot containers, group quantity stacks and hand over quest items
  - [ ] drop items back into the world
  - [ ] split stacks and cover the remaining inventory record types
- [ ] Books & signs — [formats/books](re_docs/formats/books.md)
  - [ ] `books.000` (or `books.txt`) load; reader UI; BookImagePlate illustrations

## 3. Character systems

- [ ] Stats — [stats](re_docs/stats.md)
  - [x] display starting attributes and resource values; drain stamina while running and recover it at rest
  - [ ] CStats base/effective blocks; per-class coefficient derivation
  - [ ] timed-boost list (types 0..13 fold)
  - [ ] equipment fold: 11-slot CItem array, fixpoint recompute (slot-1 port)
- [x] Equipment and appearance — [clothing](re_docs/clothing.md), [render-hero](re_docs/render-hero.md)
  - [x] equip and unequip items by slot, checking attribute requirements
  - [x] compose the hero from worn clothing codes and keep drawn weapons visible during movement
  - [x] hide the shield layer when wielding a two-handed weapon
- [ ] Inventory & character UI — [gui](re_docs/gui.md)
  - [x] inventory tabs, item dragging, equipment slots and attribute display without pausing
  - [ ] spend attribute points on the status plate
- [ ] Consumables — [consumables](re_docs/consumables.md)
  - [ ] use handler: restore/cure/invisibility/boost cases, props magnitudes
- [ ] Progression — [progression](re_docs/progression.md)
  - [ ] XP award: level-diff scaling, anti-grind jackpot, Wisdom boost
  - [ ] `XPforLevel(L) = 1000(L³−L)/3`; level-up grants (5 attr + 1 skill, +bonus)
  - [ ] level-up side effects (refills, recompute, FX/sound)
- [ ] Skills — [skill-tree](re_docs/skill-tree.md), [formats/skillcosts](re_docs/formats/skillcosts.md)
  - [ ] CSkill registry (96 skills, static ids), learn/rank-up, wgiaa costs
  - [ ] skills menu + hotbar slotting — [skills-magic](re_docs/skills-magic.md)

## 4. NPCs & AI

- [ ] Agent model — [agent](re_docs/agent.md)
  - [ ] CAgent struct: position/cell, flags words, CStats link
  - [ ] cell-grid registration + queries — [cell-grid](re_docs/cell-grid.md)
- [ ] Spawning — [formats/eggs](re_docs/formats/eggs.md), [monsters](re_docs/monsters.md)
  - [ ] `eggs.000` load; agents from class templates (deterministic stats)
  - [ ] monstergen: region → group → weighted class distribution
- [ ] NPC rendering
  - [x] render placed NPCs with class animation slots, mirrored facings, foot anchors and playback timing
  - [ ] cover hero-bank NPCs and monster sprite banks
- [ ] Scripted behaviour — [npc-ai](re_docs/npc-ai.md)
  - [x] decode agent instructions and run supported frames, waits, jumps and loops per tick
  - [x] walk, run, approach, follow and turn toward actors; play scripted actions and move the hero in cutscenes
  - [x] dispatch NPC script events and handle sight changes, hiding and revealing actors
  - [ ] implement the remaining agent commands, including combat behaviour
- [ ] Native behaviours — [ai-behaviour](re_docs/ai-behaviour.md)
  - [ ] 17 personality ticks (perceive→move / move-only / action-only families)
  - [ ] 7 group tactics
- [ ] Perception & factions
  - [ ] sight/hearing vs `hidden`/non-targetable bits — [agent](re_docs/agent.md)
  - [ ] alignment matrix, friend/foe query, runtime changes — [alignment](re_docs/alignment.md)
  - [ ] attractors (aggro points) — [combat](re_docs/combat.md)
- [ ] Barks — [monologues](re_docs/monologues.md)
- [ ] Party & minions — [party](re_docs/party.md)

## 5. Combat

- [x] draw and sheathe weapons, switch to unarmed animations and attack breakable objects
- [ ] Melee resolution — [combat](re_docs/combat.md)
  - [ ] to-hit: closed-form chance (offense/defense/level-diff/mastery), clamp 20–95
  - [ ] damage fold: 12-step recipe (class core, equipment dice + wear, keyword/skill procs, Shield Bash, Increased Damage, mastery switch, dodge)
  - [ ] defense side: hit-location roll, armorclass, durability wear
  - [ ] damage-shield absorption (SMagic type 0xe)
  - [ ] fight controllers: player request → resolve split — [fight-controllers](re_docs/fight-controllers.md)
- [ ] Ranged — [projectiles](re_docs/projectiles.md), [projectile-types](re_docs/projectile-types.md)
  - [ ] fire-time damage roll; projectile carries it
  - [ ] flight paths (linear first; helix/spline/homing later)
  - [ ] impact → target combat virtuals; arrow-skill variants
- [ ] On-hit procs — effect spawn per channel chance — [combat](re_docs/combat.md)
- [ ] Death — [death](re_docs/death.md)
  - [ ] die sequence, corpse, loot hand-off, XP award, Osiris event
- [ ] Combat feedback
  - [ ] floating text (rise 1 px/tick × 40; font-select colours) — [floating-text](re_docs/floating-text.md)
  - [ ] hit FX (additive impact effects) — [effects](re_docs/effects.md)

## 6. Magic & effects

- [ ] Effect engine — [skills-magic](re_docs/skills-magic.md)
  - [ ] the 83-id effect table (named): apply/update/remove per effect
  - [ ] `magic.cmp` phase durations (wind-up/onset/sustain/tail) — [formats/magic](re_docs/formats/magic.md)
  - [ ] props.000 curve parameterisation (damage/duration/chance) — [formats/props](re_docs/formats/props.md)
  - [ ] status-bit application (hidden/frozen/non-targetable …)
- [ ] mgcscrpt VM — [script-language](re_docs/script-language.md)
  - [ ] expression + statement interpreter (the CExpression/CStatement trees)
  - [ ] host bindings (Source*/Target*/Center*/Screen*)
  - [ ] `.mgc` programs from `flat.cmp`; sprite-list emitters — [sprite-builders](re_docs/sprite-builders.md)
- [ ] Casting
  - [ ] mana cost/recuperation, targeting modes, hotbar activation
  - [ ] summons (counts from props; owner links) — [party](re_docs/party.md)
- [ ] Area effects
  - [ ] painpoints (lingering damage fields) — [painpoints](re_docs/painpoints.md)
  - [ ] explosions — [explosions](re_docs/explosions.md)
  - [ ] screen effects (poison/ice post-process) — [screen-effects](re_docs/screen-effects.md)
  - [ ] CFireEng flame (DOOM-fire kernel, Strength buff) — [effects](re_docs/effects.md)

## 7. Story

- [ ] Osiris engine — [osiris](re_docs/osiris.md)
  - [x] decode `story.000` tables, compiled nodes, adaptors, databases, goals and actions
  - [x] evaluate event-driven rules, joins, database changes and procedures used by the opening quests
  - [x] run goal exit actions and activate supported single-parent child goals
  - [ ] complete the goal lifecycle and remaining rule semantics for the full campaign
  - [ ] DIV function bindings — incremental, quest-driven (1175 total)
- [ ] Dialogue — [dialogue](re_docs/dialogue.md)
  - [x] load `dialogs.div` and `dialogs.000`, filter by conditions and select eligible greetings by priority
  - [x] display portraits, replies, conversation history and monologues; bridge dialogue events to Osiris
  - [x] localized text (`dialogtxt.dat`) and voice hooks — [localization](re_docs/localization.md)
  - [ ] verify question ordering and remaining dialogue conditions across the campaign
- [ ] Journal — [quest-log](re_docs/quest-log.md)
  - [x] show quest entries and updates, jump to the latest entry and filter completed quests
  - [ ] bestiary and persistent conversation log
- [ ] World triggers
  - [x] resolve named locations for script targets and same-map ladder and hatch destinations — [formats/location](re_docs/formats/location.md)
  - [x] follow speakers, control the shroud and hide the HUD during scripted cutaways
  - [ ] cross-map travel and general teleporters — [teleporters](re_docs/teleporters.md)
  - [ ] no-magic zones — region lists

## 8. Persistence

OpenDivine uses its own save format.
Loading saves from the original game is not a goal.

- [x] OpenDivine quicksave (`quicksave.json`)
  - [x] save while stationary outside conversations and cutscenes; reload in play or from the main menu
  - [x] restore hero state, inventory, equipment, changed objects, dialogue flags, story progress and journal entries
  - [x] resume scripted actors with their visibility, animation, script position and active movement leg
- [ ] Multiple save slots and save selection in the menu

## 9. Economy & generation

- [ ] Trade — [items](re_docs/items.md)
  - [ ] trade UI; closed-form pricing (Trader's Tongue tiers, stack rounding)
  - [ ] merchant stock behaviours (identify-all, full durability)
- [ ] Item generation — [formats/itemgen](re_docs/formats/itemgen.md)
  - [ ] affix descriptions load; 7 target categories; CBE expression evaluator
  - [ ] generated CItemStatistics (`__G%d`)
- [ ] Treasure — [formats/treasure](re_docs/formats/treasure.md)
  - [ ] drop tables: kind selector + value roll; loot on death/chests

## 10. Polish & fidelity

- [ ] Traps — [traps](re_docs/traps.md)
- [ ] Weather (rain/storm/lightning) — [weather](re_docs/weather.md)
- [ ] GUI plates — incremental per plate — [gui](re_docs/gui.md)
  - [x] load `.bmg` layouts from `flat.cmp` for supported panels and scale the interface at 1×, 2× or 4×
  - [ ] remaining HUD actions, panels and `divevent` dispatch
- [ ] FMV playback (intro/outro `.bik`) — [fmv](re_docs/fmv.md)
- [x] Load `text.cmp` labels and `.fnt` fonts for the implemented interface — [localization](re_docs/localization.md), [formats/fnt](re_docs/formats/fnt.md)
- [ ] Minor mechanics: camera defs, ambient birds — [minor-mechanics](re_docs/minor-mechanics.md)
- [ ] Rendering fidelity gaps — [render-trace](re_docs/render-trace.md)
  - [ ] gore back-emit pass (z=30000)
  - [ ] override-sort sprites (`+0x3c & 0x200`)
  - [ ] terrain elevation in the depth sort
- [ ] Animation timing: per-descriptor frame durations, directional sub-ranges — [animation](re_docs/animation.md)
