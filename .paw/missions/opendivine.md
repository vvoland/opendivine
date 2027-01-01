# OpenDivine

## Objective

Reimplement the Divine Divinity engine in Go with enough gameplay parity to play the whole game using the player’s own copy of the original data.

## Principles

- Compare against the original and prioritize differences that affect what players can do, understand or experience.
  Don’t chase pixel-perfect matches or reproduce bugs for their own sake.
- Favor reusable mechanics over hardcoded quest paths.
- Keep changes playable and easy to review upstream.
- Maintain an illustrated devlog of meaningful discoveries, not a list of commits.
  Keep the live site current and verify every update, including its media.

## Milestones

- **Opening:** Play from character creation through the first Aleroth quests.
- **Combat:** Match the original combat and character progression.
- **Saves:** Resume original saves without losing progress.
- **Campaign:** Play through the ending, including optional quests and alternate outcomes.

## Upstream workflow

Use local `master` as the playable integration branch, not the base for upstream PRs.
Give each meaningful gameplay or engine change its own `feature/<topic>` branch.
Stack related changes on the previous feature branch, even when the stack gets deep.
Each step should be easy to review against its parent, not necessarily usable on its own.
Start a new stack from `origin/master` for unrelated work.
Verify each branch and review its diff against its parent before merging it into local `master` in dependency order.
Keep the feature branches for upstream review and record their parents in the handoff.
Keep devlog and mission updates on local `master` and out of gameplay PRs.

## Working files

Keep the devlog in `devlog/index.html` alongside the code.
Read and update `.paw/progress/opendivine.md` for the local handoff.
If it’s missing, start from the checkout and devlog, then write the first handoff after making progress.
