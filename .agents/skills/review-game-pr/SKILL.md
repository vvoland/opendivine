---
name: review-game-pr
description: Review an OpenDivine gameplay PR or stack for original-game parity, hardcoded behavior, and regressions.
---

- Prioritize completing the game over reproducing original engine bugs.
- Reimplement the engine, not the content.
  Load original assets from the player's installation; keep them out of source, test fixtures, and releases.
- Treat missing or undecodable required artwork as an installation or decoder error.
  Report the asset path or image list and cell, and stop loading the affected screen.
  Reject invented substitutes, debug-text fallbacks and tests that require them unless the original game has that fallback.
  Keep gameplay state independent of presentation and check that a broken required asset produces an actionable error.
- Trace behavior from installed assets and configuration through engine rules to the player-visible result.
  Distinguish documented format constants and test fixtures from guessed values or scene-specific overrides.
- Flag raw resource IDs in gameplay lookups, even when the asset or localized text comes from the installation.
  Use `pkg/assets/assetid` for fixed references and reject constants that replace IDs supplied by story rules or interface layouts.
- Would the same code work for another actor, item, location, language, resolution, or key binding?
- Check that decoded conditions, action arguments, and state changes are honored, not just recognized or replaced with a scripted outcome.
- Check for hardcoded assumptions about structure or order, not just names and IDs.
  Would the code still apply the engine’s rules if the same data were arranged another valid way?
- Check affected controls and launch paths against the README, including normal startup and `-skipmenu`.
  Check interactions with rendering, movement, and saved state, including failure and recovery paths.
- Test on the stated base with a representative replay and a contrasting case that would expose a shortcut.
  Separate observed behavior from inference and flag unverified assumptions.
  Use `verify-gameplay` for paired replays and `run-original-game` for reference evidence.
  Check transitions as well as endpoints: the right final position can hide a detour, a missed action or an early handoff of control.
  Check the frame before and after the change, including the unaffected case.
- Check whether a new heuristic duplicates an existing rule, table or script binding.
  Prefer the original data-driven mechanism over tuning constants to a single recording.
- Check that player-facing documentation, release notes and the engineering roadmap describe the implemented scope.
  Keep partial systems distinct from full campaign support, and distinguish published builds from development snapshots.
- Distinguish missing game data in tests from a broken installation at runtime.
  CI runs `go test ./...` without game data: `testutils.TestGameData` skips tests when no installation is available, and tagged playtests are excluded.
  Run relevant replays locally with `-tags gamedata,playtest -v` and confirm each reports `PASS` before claiming coverage.
