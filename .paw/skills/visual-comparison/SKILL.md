---
name: visual-comparison
description: Compare OpenDivine and the original game at a matched gameplay checkpoint, inspect captures and reproduce a player-visible difference.
---

# Compare one interaction

Start with a player question and a control, e.g. does the greeting fire on landing or only after walking towards the table?
Compare the same class, resolution, initial state and action, not the same video timestamp.

1. Record the source revision and build the native binary from that checkout with `go build -buildvcs=false -o _build/opendivine .`.
   Keep the last known playable build separately.
2. Check for the reviewed `_build/visual-lab` worktree, `opendivine-replay:local` Docker image and `gamedata/div.exe`.
   Use private displays, disposable game copies and no live saves or host desktop.
   If prerequisites are missing, report which ones and use existing captures only if they match the question.
3. Use the fixed `od_capture_original` and `od_capture_native` project tools through Code Mode.
   The current opening scripts stop at the cellar bed.
   For a later scene, extend the ordinary input sequence on the replay tools branch before claiming coverage.
4. Inspect the printed capture directories, `actions.log`, numbered PNGs and silent `replay.mp4`.
   Verify the last input reached the intended scene and inspect frames before and after the action.
   A successful command is not evidence that the scene played.
5. Record what each game did, the exact inputs, build, evidence paths and what remains uncertain.
   Keep automated checks separate from visual observations.
   Prioritize differences that affect play over pixel matching.

If an authorized local vision minion is available, ask it to compare a matched pair without giving it the suspected explanation.
Check its claims against the frames yourself.
