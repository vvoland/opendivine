# Status — how playable is OpenDivine?

**You can play parts of the opening in Aleroth, but not the full game.**
You can loot the basement, meet Joram, watch Lanilor and Mardaneus argue, and complete George’s herb delivery.
Monster combat, character progression and most story events are still missing.

This page tracks the *player experience*.
See [ROADMAP.md](ROADMAP.md) for the engineering plan and [re_docs](re_docs/) for reverse-engineering notes.

## Exploring the world

- [x] The whole world renders — terrain, decals, objects, with the
  original engine's depth sorting
- [x] Ambient animated world props — torches and candles
- [x] Walk around: click-to-walk and WASD, camera follow, zoom
- [x] Walls and furniture block you (the engine's cell-grid collision; opening a door really unblocks its cells)
- [x] Walk around obstacles to reach pickups and some interactive objects
- [ ] General pathfinding for click-to-walk destinations
- [x] Roofs fade when you enter or leave a building in Aleroth
- [x] See your hero through roofs and walls when walking behind buildings
- [x] Reveal the map as you explore and keep explored ground visible when revisiting an area in the same session
- [ ] Day/night cycle (light tint, clock)
- [ ] Weather
- [ ] Map / minimap

## Your character

- [x] Walk or run with all six heroes, spending and recovering stamina
- [x] Show equipped gear and draw weapons in combat mode
- [x] View attributes and equipment, track health, mana, stamina and experience
- [ ] Level up and learn skills

## Items

- [x] Hold Alt to reveal item labels, inspect stats and click a label to pick up the item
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

- [x] Watch the camera follow the healers during their argument, with the HUD hidden
- [x] See NPCs turn, walk around obstacles and follow one another in scripted scenes
- [x] Choose dialogue replies and review conversation history
- [x] Track dialogue-driven quests in the journal and hand over quest items
- [ ] General NPC schedules and reactions
- [ ] The main story progresses (Osiris script engine)

## Doors, chests & the interactive world

- [x] Watch doors swing open and chest lids lift as you use them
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

OpenDivine uses its own saves and does not plan to load saves from the original game.

- [x] Quicksave while stationary outside conversations and cutscenes, then reload in play or from the menu
- [x] Restore your inventory, equipment, quest progress, changed objects and NPC movement on reload
- [ ] Multiple save slots
