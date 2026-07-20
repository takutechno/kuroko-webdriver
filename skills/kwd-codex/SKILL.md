---
name: kwd-codex
description: Use Kuroko WebDriver (kwd) to safely inspect, navigate, interact with, and verify a locally running Chrome browser. Use for browser tasks where Codex needs compact DOM output, reusable element refs, cautious form interaction, or bounded screenshots.
---

# Kuroko WebDriver

Use `kwd` as the browser-control CLI. Prefer the repository binary as `./bin/kwd`; use `kwd` only when it is already on `PATH`.

## Standard Flow

1. Start or diagnose Chrome when needed.

   ```bash
   ./bin/kwd doctor
   ./bin/kwd start --wait-ready-timeout 15s --retry 3
   ```

2. Use the shortest safe inspection that answers the task. If the page type or relevant region is unknown, start with a summary and then scope the DOM. If the task already provides an exact accessible label, prefer `--label`; label actions reject ambiguous matches by default and avoid a discovery round trip.

   ```bash
   ./bin/kwd read --summary
   ./bin/kwd read --xpath "//main" --interactive-only --compact --max-depth 2 --refs
   ```

3. Use a fresh `ref` when the target label is unknown, when several controls need comparison, or when the page has no reliable accessible label.

   ```bash
   ./bin/kwd extract --ref "@r..." --max-chars 400 --trim-whitespace
   ./bin/kwd click --ref "@r..." --wait-after dom-stable
   ./bin/kwd type --ref "@r..." --text "value"
   ```

4. Verify every state-changing action. An exact `--wait-after text-change:<expected>` with `--strict-wait` is sufficient when that condition proves the task result; otherwise use a scoped `read` or `extract`.

5. Capture an image only when text and DOM output cannot answer the question. Bound its size and count.

   ```bash
   ./bin/kwd capture --xpath "//main" --max-bytes 300000 --task-id task-1 --max-captures 1
   ```

## Safety Rules

- Stop on ambiguous label resolution; do not add `--first-match` unless the user has made the intended target unambiguous.
- Treat stale refs as a signal to re-read the page; do not reconstruct an old XPath by guesswork.
- Do not bypass CAPTCHA, MFA, rate limits, or other trust checks.
- Ask before actions with irreversible external effects, including submitting forms, publishing content, purchases, account changes, or sending messages.
- Keep reads scoped and prefer `extract` over full-page output when only text is needed.
- Prefer fewer model-visible command boundaries when the same safety checks can run inside an existing action.
- Batch a deterministic sequence with shell `&&` only when the action is reversible or already approved, every argument is fixed and safely quoted, no later target depends on an earlier output, and each command already fails safely. Never interpolate page-derived text into a batched shell command.

## Recovery

- `target not found` or stale ref: repeat scoped `read --refs`, then choose a new ref.
- tab mismatch: inspect `./bin/kwd tab list`; use `tab new` or `--tab` deliberately.
- Chrome unavailable: run `./bin/kwd doctor`, then start Chrome through `kwd` if appropriate.
