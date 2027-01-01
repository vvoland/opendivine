---
name: devlog
description: Maintain the illustrated OpenDivine devlog and verify that the existing live site is up to date.
---

# Tell the story of a discovery

Look at the door experiments and the cellar comparison in `devlog/index.html` for the editorial style.
Group related work into one question a player would care about.
Show the surprising result, what we tried, what changed and what we still don’t know.
Skip routine commit summaries.

Use a matched pair, a short silent clip or a diagram drawn from verified data.
Label original and native evidence, give the image useful alt text and explain where to look in the caption.
Never present a test-only result as live footage.
If visual evidence is missing, record the capture needed in the local handoff.

Add new articles above the latest entry on local `master` and preserve existing anchors.
Keep raw captures and proprietary assets out of Git.
Check unique IDs, fragment links and media references before committing the page separately from gameplay work.

## Keep the live site current

Check for pending updates on resume and verify every finished edit in the same pass, including corrections.
No separate editorial review is needed.
Respect the session’s permissions for publishing changes.

1. Check the current page at `http://127.0.0.1:8080/` against the last verified deployment.
   If it already matches the intended page and media, don’t publish twice.
   Stop on unexpected live edits or symlinks.
2. Use the existing host site at `$HOME/.local/share/opendivine-devlog`, not the checkout or port 9995.
   Stage only the story’s reviewed media under fresh names, then atomically replace the index with the committed HTML.
3. Fetch the page and each changed asset over HTTP.
   Verify bytes, article anchor, media type and successful decoding, not just HTTP status.
4. Record the verified revision and article URL in `.paw/progress/opendivine.md`.
   If deployment or verification is blocked, record the pending revision and tell the user what remains unverified.
