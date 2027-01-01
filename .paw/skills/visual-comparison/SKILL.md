---
name: visual-comparison
description: Run Wine and native OpenDivine replays, compare captures at matched gameplay checkpoints and reproduce player-visible differences.
---

# Compare one interaction

Start with a player question and a control, e.g. does the greeting fire on landing or only after walking towards the table?
Compare the same class, resolution, initial state and action, not the same video timestamp.

## Replay the warrior opening

Run from the checkout under test on Linux with Docker and a clean English install without saves at `./gamedata` or `$OPENDIVINE_GAMEDATA`.
Docker mounts the install read-only and runs each game offline on a temporary copy with a private 1024×768 display.
Never use the live install or host desktop for input automation.
If prerequisites are missing, report which ones and use existing captures only if they match the question.

Record the source revision and keep the last known playable build separately.
Build the native binary and prepare `opendivine-replay:local` if the image is missing or `hack/Dockerfile.replay` changed.

```fish
mkdir -p _build
go build -buildvcs=false -o _build/opendivine .
bash hack/replay-docker.sh build
```

For the default route, use `od_capture_original` and `od_capture_native` through Code Mode.
The equivalent commands are:

```fish
bash hack/replay-docker.sh original
bash hack/replay-docker.sh native _build/opendivine
```

The default route attempts to decline Joram’s healing fee and open the quest log.
Prefix both commands with `env OPENING_ROUTE=healing` to accept the fee or `env OPENING_ROUTE=chest` to try the cellar chest instead.
For a later checkpoint, extend the ordinary input sequence in `hack/reference-opening.sh`.
For open-ended comparisons with an authorized local vision model, see [Paired visual playtests](scenarios.md).

## Verify the checkpoint

Inspect `actions.log`, numbered PNGs and silent `replay.mp4` in the printed capture directories under `_build`.
Verify the last input reached the intended scene and inspect frames before and after the action.
A successful command is not evidence that the scene played.
Record what each game did, the exact inputs, build, evidence paths and what remains uncertain.
Prioritize differences that affect play over pixel matching.

Keep automated checks separate from visual observations.
Run `go test -tags=playtest -run '^TestPlay' ./internal/game` for movement checks without game files.
With `./gamedata`, run `bash hack/check-opening.sh` for opening checks or `go test -tags=playtest,gamedata -run '^TestPlay' ./internal/game` for the full set.

If an authorized local vision minion is available, ask it to compare a matched pair without giving it the suspected explanation.
Check its claims against the frames yourself.
