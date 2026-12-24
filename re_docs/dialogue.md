# Dialogue system

`DivDialogSystem.dll` (`CDivDialogSystem`) runs branching NPC conversations separately from the [Osiris story VM](osiris.md).
The DLL evaluates dialogue flags itself: the story can change them, but it doesn't precompute which questions are available.
The **graph** is in `dialogs.div`; `dialogs.000` contains **state only**.

Sources: [ermerp's follow-up to issue 25](https://github.com/vvoland/opendivine/issues/25#issuecomment-7994745186) and [Rivellon Renewed: dialogs](https://github.com/ermerp/rivellon-renewed/blob/main/docs/re/dialogs.md) for Steam 1.0062A.
The layout checks below use the shipped English files.

## API (`CDivDialogSystem` exports)

```text
LoadDialogSystem(path, callback)   load the dialogue database + an event hook
Load(path) / Save(path)            (de)serialize dialogue state
StartDialog(id)                    begin conversation `id`
GetNumQuestions()                  number of player response options now
GetQuestion(i) → wchar_t*          response text i (UTF-16)
GetQuestionNodeID(i) / GetAnswerNodeID()   node ids for traversal
GetAnswerText() → wchar_t*         the NPC's current line (UTF-16)
GetAnswerSoundName() → char*       voice clip for the line
SelectQuestion(i)                  pick response i → advance the tree
EventChanged(flag, bool)           set a dialogue flag (gates branches)
ResetDialogState()
```

`LoadDialogSystem` loads the localized graph at startup **and on save restore**, before `Load` applies the saved state.
A change to the graph therefore reaches existing games, but won't necessarily undo a saved change to a line's availability.

## Data files (`localizations/<lang>/`, `main/startup/`)

All integers below are little-endian.

### `dialogids.dat` — dialogue flag/event registry ✅

```text
u32  version (= 1)
u32  count   (= 1455)
Record[count]:
    u32   name_len
    char  name[name_len]      // no NUL
    u32   id
u32  actor_count (= 490)
Record[actor_count]           // same layout
```

The first table names branch flags, e.g. `zandalor_player_is_rescued_by` (id 0), `player_is_survivor` (2), `player_is_warrior` (3), `player_is_mage` (4) and `player_is_female` (5).
The second names actors and dialogue actions, e.g. `Aenora`, `Albin`, `Alchemist`, `AcceptTradeStolenItems`.
The two tables consume the file exactly (60971 bytes).

### `dialogtxt.dat` — localized text ✅

```text
u32  version (= 1)
u32  flag    (= 1)
u32  count   (= 7583)
Pair[count]:
    u32  offset                     // byte offset into the blob below
    u32  byte_len
u8   blob[]                         // obfuscated UTF-16LE strings
```

`blob` starts at `12 + count*8`; string *i* is `blob[offset_i : offset_i + byte_len_i]`.
Subtract 1 from each byte **before** decoding UTF-16LE (compare [CMP archive names](formats/cmp.md)).
The last pair ends exactly at EOF.

```text
[200]  "Greetings, my friend. Please tell me your name."
[2]    "Let's just say I'm naturally resourceful..."
[1000] "They do say that the sewers under the town connect to ancient
        dwarf-built passages. …there's a secret underground entrance to
        Stormfist Castle, if you know where to look."
```

### `dialogs.div` — conversation graph

The loader (`0x10003c00` → `0x10003bc0` → `0x10002f90`) allocates `0x68` bytes per line in memory, **not** a fixed-size record on disk.
In the following layout each list is a `u32` count followed immediately by its elements.

```text
u32[3] header                         // 1, 6, 11 in the English file
list<Dialog> dialogs

Dialog:
    u32 dialog_id
    list<Line> lines

Line:
    u32 line_id                       // dialog_id << 16 | local line number
    u32 text_index                    // dialogtxt.dat
    u32 greeting
    u32 voice_len; byte[voice_len] voice_name
    u32[2] unknown                    // +0x28, +0x2c in memory
    list<u32> required, excluded      // flag ids: conditions
    list<u32> set, clear              // flag ids: effects
    u32 ends_talk, once_only, priority, order, initially_allowed
    list<Link> links

Link:
    u32 kind, target_line_id
```

Walking `localizations/english/dialogs.div` this way consumes all 635842 bytes: 490 dialogs, 7583 distinct line ids, text indices 0–7582 and 15446 links.
All link targets resolve to lines in this file.

### `dialogs.000` — startup and saved state

```text
u32 version (= 1)
u32 flag_count
{ u32 flag_id; u8 set } × flag_count
u32 line_count
{ u32 line_id; u8 greeting; u8 seen; u8 allowed } × line_count
```

The flag map is sparse: an event not yet encountered may be absent.
The three bytes per line correspond to `+0x09`, `+0x08`, `+0x5c` in that order; **`+0x08` is not a line id**.
In `main/startup/dialogs.000` the first 39 records are flags, not conversation roots.
At offset 203 the value 7583 is the line count, not a text sentinel.
The line ids match the graph exactly; `8 + 39×5 + 4 + 7583×7 = 53288` bytes reaches EOF.
No conditions, effects, links or localized text are saved here.

## Branch gating and links

`StartDialog` chooses an eligible greeting; thereafter the NPC speaks an answer and the player selects from the currently offered questions.
A link offering a line for this conversation and the line passing its own gate are separate requirements.

**Eligibility** (`0x100040a0`): look up the flag **values**, not just key presence, via `0x100038e0` in the map at `CDivDialogSystem+0xc0`.
The following offsets are on the **line**, not on the system or an STL map node:

```text
all flags in required (count +0x30, array +0x34) are true
and no flag in excluded (count +0x38, array +0x3c) is true
and not (once_only [+0x51] and seen [+0x08])
and allowed [+0x5c]
```

`0x100041c0` compares priorities (`+0x54`, default `0xf4240`) when building the choices.
`GetNumQuestions` (`0x100020a0`) and `SelectQuestion` (`0x10005480`) enumerate entries with a nonzero visible byte (`+0x10` on the question-map entry).
`EventChanged` (`0x10004aa0`) writes the flag map; it doesn't rebuild an already displayed list of choices.

**Taking a line** applies the set and clear lists (`+0x40/+0x44` and `+0x48/+0x4c`), not a second pair of conditions.
`0x10005030` processes the links (`+0x60` count, `+0x64` array; reader `0x100010c0`).
The dispatch at `0x10005082` uses the **first** word as a kind (jump table `0x100052c8`); the **second** identifies another line, not a flag.

| Kind | Effect on target line |
|---|---|
| 1 | Withdraw it for this conversation. |
| 2 | Offer it for this conversation. |
| 3 | Say it next. |
| 4 | Use it to start the next conversation. |
| 5 | Set `allowed` and offer it. |
| 6 | Clear `allowed` across conversations. |

Kinds 5 and 6 change the byte persisted in `dialogs.000`; kinds 1 and 2 only change the current offers.
Kind 4 exists in the dispatch but did not occur in the English graph checked above.
A premature kind 6 can leave a conversation without a way forward even after reloading (see the [Zaknadrix example](https://github.com/ermerp/rivellon-renewed/blob/main/docs/re/dialogs.md#the-faults)).

## Engine bridge — the conversation manager (`.\Dialog\dialogman.cpp`)

**Clicking a friendly agent** (`div.exe:0x4a5760`) uses the [hero's visibility test](npc-ai.md#single-target-sight-tests), turns the hero (`0x429c20`) and, if the person's `+0x1b0` is −1, calls `0x50da50` to queue story event `0x1500014` with both ids.
The handler starts no walk: a conversation can open anywhere within sight, unlike using a nearby object.

**Opening a conversation** (`0x4724c0`): resolve the NPC via the agent manager `[0x658d50]` (`mgr+0xc + idx*4`), set the player context (`[0x658c04]+0x47c`, via `0x4a3ca0(player, 2)`) and call `StartDialog` with the dialog id.
The DLL singleton (`[0x10017140]`) holds the line map at `+0xa4`, question structures at `+0x88`/`+0x9c`, and current answer state at `+0xb8`/`+0xbc`.
The GUI lists `GetQuestion(i)` for `0 ≤ i < GetNumQuestions()`, calls `SelectQuestion(i)` and reads the NPC reply via `GetAnswerText` (`0x10004780`) and `GetAnswerSoundName` (`0x10004800`).
`GetAnswerNodeID` (`0x10002060`) and `GetQuestionNodeID` (`0x10002120`) expose the corresponding ids.

**Restoring** (`0x472940` → `0x472750`): reconstruct the DLL singleton and call `LoadDialogSystem(folder, callback)` before loading state.
The wrapper handles gender-specific paths (`male`/`female` subdirectories); the English graph checked above is directly under `localizations/english/`.
Keep this state separate from the [DialogLog](formats/savegame.md).

**Osiris ↔ dialogue:** the story's `DIALOG_EVENT` handler (`0x50c0a0` → `0x472550`) forwards `(flagId, value)` to `EventChanged`.
In the reverse direction the `(int, bool)` callback registered with `LoadDialogSystem` reports dialogue events to the game.
The story can also restrict early closing via `DefaultDialog` and `DialogEnableCloseButton`.
