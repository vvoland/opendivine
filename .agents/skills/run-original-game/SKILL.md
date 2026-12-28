---
name: run-original-game
description: Run the original Divine Divinity div.exe under Wine to capture screenshots, inspect gameplay and tooltips, or verify OpenDivine behavior against the original game.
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

## Finish

Always run `bash hack/reference.sh stop "$s"` when done, including after a failed route.
Sessions expire after 10 minutes idle or 30 minutes total.
Captures remain under `_build` after cleanup.
For a requested screenshot, preserve the unedited frame and label any crops separately.
Keep game files, logs and screenshots out of commits.
