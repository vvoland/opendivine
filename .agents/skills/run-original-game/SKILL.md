---
name: run-original-game
description: Run the original Divine Divinity div.exe under Wine to capture screenshots, inspect gameplay and tooltips, trace sound and voice calls with WineDbg, or verify OpenDivine behavior against the original game.
---

# Capture the original game

Use the installed game, not an OpenDivine build, for reference screenshots.
Run from the repository root in the same Debian amd64 dev container throughout the session.
Use `gamedata/div.exe` or set `OPENDIVINE_GAMEDATA` to the installation directory for the start command.
If the installation is missing, ask for it rather than reconstructing a screenshot.

## Start a session

- If Wine or the 32-bit graphics libraries are missing, run `bash hack/install-deps.sh wine` as root in the dev container.
- Run `bash hack/reference.sh start` and save the last stdout line, `_build/reference.XXXXXX`.
- Use that exact relative path as `$s` below, substituting it directly in each new shell call.
- Inspect `$s/0001.png` with `read_file` before sending input.

The launcher copies the installation to temporary storage and uses a private 32-bit prefix and 1024×768 Xvfb desktop.
Do not launch `div.exe` in the user's installation or send input to their desktop.
For a menu-only smoke test, `bash hack/reference.sh` opens Options, presses Escape, checks the menu and exits.

## Drive the desktop

Each command prints the newest PNG path.
Read the capture before deciding what to do next.
Use original pixel coordinates even when viewing a scaled preview.

```sh
bash hack/reference.sh capture "$s"
bash hack/reference.sh move "$s" 762 329 1 1
bash hack/reference.sh click "$s" 762 329 2 2
bash hack/reference.sh key "$s" i
bash hack/reference.sh drag "$s" 616 480 480 510
```

The optional last pair for move, click, key and capture is frame count (1–20) and delay in seconds before each frame (0–2).
One command sends the input once, not once per frame.
Use `move` rather than `click` for a tooltip.
If the scene differs or a command times out, inspect `actions.log`, `wine.log`, the numbered frames and any `failure.png` before sending more input.
Never blindly repeat a click.

## Example: starting basement knife

From the English main menu, choose New Game, select the male warrior, then start.
Check the class selection and wait for the bedside scene before moving.

```sh
bash hack/reference.sh click "$s" 512 385
bash hack/reference.sh click "$s" 278 330
bash hack/reference.sh click "$s" 963 720 6 2
```

Walk around the wall toward the barrels.
Check the camera after each click and adjust if needed.

```sh
bash hack/reference.sh click "$s" 350 458
bash hack/reference.sh click "$s" 410 320
bash hack/reference.sh click "$s" 334 396
bash hack/reference.sh click "$s" 350 430
bash hack/reference.sh move "$s" 434 383 1 1
```

If the tooltip says Barrel, locate the blade on the barrel lid and move a few pixels along it.
Record the exact wording, colors and values in the capture.
Compare fresh sessions before treating values as constants: the same placement yielded Cracked Knife (1/1) and New Knife (8/9) on different runs.
Distinguish observations from inferred engine rules.

## Compare motion and frames

For movement, add `RECORD_REPLAY=1 REPLAY_FPS=60` to the launch, not to individual inputs.
Choose **one** of these commands per session and inspect the first frame before acting:

```fish
env RECORD_REPLAY=1 REPLAY_FPS=60 bash hack/reference.sh start
env RECORD_REPLAY=1 REPLAY_FPS=60 bash hack/reference.sh native _build/od
```

The second command requires a local OpenDivine binary built with `go build -o _build/od .` and is **not** original-game evidence.
Use the same class, scene, camera, scale and input sequence; check each screen because menu coordinates differ.
For the existing guarded opening route, see `hack/reference-opening.sh` (no argument for Wine, binary path for native).
Label each session with the executable, revision, scenario and relevant settings.

Recording requires FFmpeg with X11 capture and libx264 accessible to the session user.
It starts after the initial screenshot, records video only for up to 420 seconds, and defaults to 15 fps (also accepts 30 or 60).
Stop the session before reading `replay.mp4` so the trailer is written.
Use `actions.log` to find the start of recording relative to inputs, not as a frame-accurate clock.

With `s` set to the stopped session directory, adjust the times and crop for the scene:

```fish
python3 hack/frames.py sheet "$s/replay.mp4" "$s/overview.png" --start 2 --fps 4
python3 hack/frames.py motion "$s/replay.mp4" --start 2 --frames 60 --crop 180 120 160 180 > "$s/motion.csv"
```

- Start with a contact sheet of a recording supplied by the user or a replay.
  The 16 samples run left to right, then top to bottom; use `--crop W H X Y` for detail.
- Measure a textured patch of static scenery without the HUD, cursor, hero or moving effects.
  The CSV gives the shift from the previous decoded video frame, positive right and down, not the camera position or the engine tick.
  Check a second patch and inspect `ambiguous`, `at-limit` or unusually high error samples before interpreting them.
  Increase `--radius` only if nearby frames can genuinely move that far.
- Measure the actor’s feet against that scenery, not the top of a changing sprite.
  Subtract the background shift from the actor’s screen shift and divide by zoom to estimate world movement.
  With a centered actor the background moves opposite to the actor’s world motion.
  Check starts, turns, holds, door crossings and final poses, not just total travel time.
  Repeated frames can be capture duplicates, pose holds or turn pauses; a 60 fps file does not establish 60 simulation ticks per second.

For pixel comparisons use original PNG captures rather than compressed video frames.
With `ref` and `native` set to matching PNG paths:

```fish
python3 hack/frames.py compare "$ref" "$native" _build/pair.png --crop 580x230+222+538
```

The panels are first image, second image and absolute RGB difference, at native scale.
Use an unaligned comparison first so a placement bug stays visible.
For incidental camera shifts only, add e.g. `--align 6` to search within six pixels and compare the overlap.
Record the offset; a low sampled grayscale score is not a pixel match.
Never align away the movement or UI position under test.

## Correlate state with WineDbg

For non-audio investigations, use the guarded session trace below as the pattern, not its audio addresses as gameplay probes.
Verify the instruction and register layout for the installed build using the relevant RE notes before adding a local probe.
Log the shared elapsed milliseconds, actor identity, world position, facing and the specific state under test (for example indoor flags) on the same update.
Correlate with `actions.log` and the nearest frames on either side of the change.
Trace both sides of a boundary and a control case; separate observed values from conclusions about the rule.
Use an uninstrumented replay to measure timing because breakpoints can stall the game.

## Trace original sound effects and voices

Use `bash hack/reference.sh start --trace-audio` instead of `start` when checking which sound a game action requests.
This requires Python 3 and WineDbg and only accepts the checked `div.exe` build.
Never bypass the build check: the breakpoints and register layout depend on it.
The session attaches one debugger inside the disposable prefix and uses a silent ALSA device.
Use the normal input and stop commands above, not a second debugger.

Compare `audio.log` with `actions.log` in the capture directory, using the shared millisecond timestamps.
Inspect the screenshots too: no sound after an ignored key proves nothing.
Check `wine.log` on failure and stop the session if it is still running.

- `sound (2, 7, 0, 10) from 0x45b701` is a resolved `nsound.dat` class and the return address of its caller.
  The tuple is `(domain, key_a, key_b, key_c)`; see `re_docs/formats/sound.md`.
  The breakpoint at `0x548b12` reads the four words at `ESI+4` after lookup, so repeated requests still appear even when the file is cached.
  Resolve the class in the bank and check all its variants, not just filenames that sound plausible.
- `voice voice\i1. from 0x474e67` is a voice request at `0x54aa90`, before suffix resolution.
  Check the selected locale's `voice.cmp` for `voice/i1.ogg` and watch for later fallback requests.
- These are requests, not proof of audible output or of a particular random variant.
  Don't use debugger timings as precise playback durations.

For a quick check, choose the male warrior as above and look for the introduction voice request.
At the bedside press `c`, then click Fight at `(598,746)` twice, checking each capture.
The key changes stance silently; each click requests `(2, 7, 0, 10)` (`MMScroll.wav`).
Repeat with the knife equipped to separate the pickup sound from the stance change.

## Check OpenDivine playback without speakers

In the Linux dev container, run the OpenDivine build from the repository root using the paced ALSA meter:

```fish
go build -o _build/od .
env ALSA_CONFIG_PATH=$PWD/hack/audio-meter.conf xvfb-run -a _build/od -skipmenu -w 1024 -h 768 -zoom 1 -class warm
```

For automated input, run the game and `xdotool` in the same private `xvfb-run` session and stop the game when done.
Do not pass this config to the Wine launcher, which changes directories and users.
The meter prints the stream format, signal onset and gaps of at least 150 ms to stderr, without saving any audio.
Check for the format line: a different backend such as PulseAudio can bypass ALSA.
An unpaced null device can finish a 24-second speech in a single frame.
Use the real Ebiten update loop and compare transitions with the recording lengths, then skip a line and check the next speaker and story event.
For a simple effect, open the basement chest, take the gold and close it with a pause between actions.
Three bursts check playback, not clip identity, volume or sound quality.
Continuous music masks gaps, so isolate voice or effect playback before attributing a burst to a specific action.

## Finish

Always run `bash hack/reference.sh stop "$s"` when done, including after a failed route.
Sessions expire after 10 minutes idle or 30 minutes total.
Captures remain under `_build` after cleanup.
For a requested screenshot, preserve the unedited frame and label any crops separately.
Keep game files, logs and screenshots out of commits.
