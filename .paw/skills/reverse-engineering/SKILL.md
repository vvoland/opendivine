---
name: reverse-engineering
description: Trace an OpenDivine gameplay discrepancy through original game data, Osiris rules and engine behavior before changing the implementation.
---

# Investigate one discrepancy

State the expected behavior and a result that would disprove it.
Check `re_docs/` and the existing readers in `pkg/assets` before writing a probe.

1. Reproduce the smallest difference using ordinary inputs and a negative control.
   Use the visual-comparison skill for paired observations.
2. Follow the relevant data into `internal/game`.
   For a story event, trace the actor or placement, event arguments, active goal, guards and ordered actions.
   For travel, distinguish the object instance handle from its sprite, trap and destination IDs.
3. Separate observed behavior, decoded facts and hypotheses.
   Cite reproducible inputs, record IDs or original executable version and addresses as appropriate.
   An action present in a story file does not prove that the game dispatches it.
4. Test the suspected cause with the smallest behavioral check that would fail before the fix.
   Keep data decoding in `pkg/assets` and gameplay in `internal/game`.
   Before adding a resource lookup, check whether a story rule or interface layout supplies the ID.
   For fixed resource IDs, reuse or add a named constant in `pkg/assets/assetid/ids.go` rather than indexing a table with a number in gameplay code.
   Don’t hardcode a quest path or require the original executable for runtime lookups.
5. Replay the original failure and the control after the change.
   Note any assumptions still unverified in the original game.

For a second opinion, give an available minion a bounded excerpt and ask for the exact condition that contradicts the hypothesis.
Keep raw game files and scratch probes out of commits.
