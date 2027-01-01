---
name: verify-gameplay
description: Reproduce and verify an OpenDivine gameplay change against the original game, a recording or a playable scenario, including intermediate behavior and regression coverage.
---

# Verify a gameplay change

1. Define the player-visible claim and the smallest scenario that would refute it.
   Record the build, installed game version and language, hero, starting state, route, camera, zoom, input and expected transition.
   Keep any user recording intact and locate the first divergent moment before changing code.
2. Load `run-original-game` for original-game evidence and paired capture commands.
   Reuse labeled reference captures when they actually cover the same scenario.
   Distinguish original observations, decoded data, player recollections and hypotheses.
   If the installation or tools are unavailable, state which comparison remains unverified.
3. Reproduce the failure on the unfixed build, then repeat on the candidate with the same setup.
   Use normal startup when it matters: a direct spawn or `-skipmenu` can bypass story triggers, character creation or saved state.
   Stop at unexpected screens instead of blindly replaying input.
4. Compare the sequence and one contrasting case that could expose a shortcut.
   For a walk, check the first heading, obstacle approach, turn, crossing, arrival and handoff of control.
   For a dialogue, check speaker, options, dismissal, callbacks and the next interaction.
   For an interaction, check reach, collision, appearance, sound, inventory and reload where relevant.
   Inspect the transition on both sides: reaching the right room does not prove the actor avoided doubling back.
5. Add a regression test only for a concrete missing invariant.
   State the failure it protects against first and choose an observable assertion that would fail on the old behavior.
   Prefer a data-free case for general rules and a shipped-data replay when the binding or scene itself matters.
   Keep game files and private captures out of fixtures and commits.

## Run the right checks

Run only the checks relevant to the change, from the repository root:

```fish
go test -count=1 ./...
env TEST_GAMEDATA_PATH=$PWD/gamedata go test -count=1 -tags=gamedata -v ./pkg/assets/objects
env TEST_GAMEDATA_PATH=$PWD/gamedata xvfb-run -a go test -count=1 -tags=gamedata,playtest -v -run '^TestPlayHerbDelivery$' ./internal/game
xvfb-run -a bash hack/check-opening.sh
```

The first command matches CI’s test selection, not its data availability.
CI has no game installation: some tests skip, and build tags exclude others entirely.
Adjust package and scenario names to the change; the opening suite requires a readable `gamedata/div.exe` in the checkout.
The suite checks for each expected pass; for individual tests verify the named `PASS` lines yourself.
`SKIP`, an empty match and a zero exit status alone do not prove a scenario ran.
Use the existing X display instead of `xvfb-run -a` where appropriate.

For changed-line lint, `make -f lint.Makefile golangci-lint` prints the comparison base.
For an already pushed branch or an exact CI reproduction, use `env WSL_BASE=BASE_SHA make -f lint.Makefile golangci-lint` with the job’s base SHA in a checkout with that history.

Report which builds were compared, the first divergence, what changed at that point, and what was not exercised.
Do not call a replay, a single screenshot or a successful package test full-game parity.
