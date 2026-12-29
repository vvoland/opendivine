# Status — how playable is OpenDivine?

**You can play parts of the opening in Aleroth, but not the full game.**
You can loot the basement, meet Joram, watch Lanilor and Mardaneus argue, and complete George’s herb delivery.
Monster combat, character progression and most story events are still missing.

This page tracks the *player experience*.
See [ROADMAP.md](ROADMAP.md) for the engineering plan and [RE_STATUS.md](RE_STATUS.md) for reverse-engineering progress.

## Exploring the world

- [x] The whole world renders — terrain, decals, objects, with the
  original engine's depth sorting
- [x] Ambient animated world props — torches and candles
- [x] Walk around: click-to-walk and WASD, camera follow, zoom
- [x] Walls and furniture block you (the engine's cell-grid collision; opening a door really unblocks its cells)
- [x] Walk around obstacles to reach pickups and some interactive objects
- [ ] General pathfinding for click-to-walk destinations
- [ ] Roofs hide when you step inside a building
- [ ] Day/night cycle (light tint, clock)
- [ ] Weather
- [ ] Map / minimap

## Your character

- [x] Choose a hero and walk or run with all six character models
- [x] Show equipped gear and draw weapons in combat mode
- [x] View attributes and equipment, track health, mana, stamina and experience
- [ ] Level up and learn skills

## Items

- [x] Inspect and pick up equipment, potions and quest items
- [x] Organize inventory and equip weapons and armour
- [x] Keep equipment condition across pickup and reload
- [ ] Generate the full range of item modifiers
- [ ] Use potions, scrolls and books
- [ ] Drag items into the world
- [ ] Shops and trading

## Combat & monsters

- [ ] Monsters spawn
- [ ] Fighting (melee, ranged, damage, death)
- [ ] Magic and skills

## Story & people

- [x] Meet village NPCs and see scripted movement in the opening scenes
- [x] Choose dialogue replies and review conversation history
- [x] Track dialogue-driven quests in the journal and hand over quest items
- [ ] General NPC schedules and reactions
- [ ] The main story progresses (Osiris script engine)

## Doors, chests & the interactive world

- [x] Open and close doors
- [x] Extinguish and relight candles and torches
- [x] Break objects in combat mode, including multi-stage destruction
- [x] Open unlocked containers and take items from their inventories
- [x] Travel through linked ladders and hatches
- [x] Watch George unlock the bedroom door, walk over, and open it during the herb quest
- [ ] General key use, levers, teleporters and traps

## Sound & video

- [x] Main-menu music
- [x] Region-based in-world music with smooth fades and shared-track continuity
- [ ] Day/night ambient sound
- [x] Terrain footsteps, item pickups, object interactions and HUD clicks
- [x] Recorded NPC dialogue and cutscene speech where supported
- [ ] Intro/outro movies

## Saving

- [x] Quicksave while stationary outside conversations and cutscenes, then reload in play or from the menu
- [ ] Multiple save slots and original game save compatibility
