# OpenClaw Integration Guide

日本語: [openclaw.ja.md](openclaw.ja.md)

OpenClaw support is optional. This guide focuses on low-cost operating patterns and on how to use the bundled skills and bridge without making OpenClaw the center of the repository.

## Low-Cost Operating Rules

1. Start with the smallest possible scope.
   - Prefer `read --xpath --interactive-only --compact` or `extract --xpath`
   - Add `--refs` only when you expect to reuse the same targets later
2. Split search and detail pages into separate passes.
   - Use `extract` to skim search results
   - Use `read --xpath` only on the relevant part of the detail page
3. Prefer interactive candidates.
   - Use `interactive=true` as the first filter
   - Use `read --interactive-only --compact --refs` before `click`, `type`, `capture`, or `extract --ref`
4. Keep visual checks local.
   - Use `capture --xpath` only for the area that actually needs inspection
5. Fall back in stages.
   - Read to identify scope first, then extract minimal text

## A Typical Low-Cost Flow

1. Extract the search result list with `kwd search` and `kwd extract --xpath`
2. Pick the top few links to inspect
3. Read only the needed area on each detail page with `kwd read --xpath --compact`
4. Summarize or compare using the structured output

## Prompting Pattern

Use instructions like the following to keep OpenClaw aligned with the low-cost path:

```text
Use the following rules.
- Prefer extract on the results page and keep only the top 3 results
- Use read --xpath --compact only on the relevant article body
- Reuse refs from read --refs for repeated buttons or inputs
- Use screenshots only as a last resort
```

See `docs/openclaw-prompts.md` for more examples, `docs/openclaw-checklist.md` for an operational checklist, and `docs/openclaw-plugin.md` for plugin and bridge design details.

## Skills and Workspace Setup

If you call `kwd` from OpenClaw directly, use the bridge in `plugins/openclaw-kwd/`.

OpenClaw typically prefers `<workspace>/skills`. The `skills/` directory in this repository is intended to be copied into an OpenClaw workspace or added as an extra skills directory.

```text
./skills/
  kwd-basic/
    SKILL.md
  kwd-form/
    SKILL.md
```

### Recommended Setup

```bash
mkdir -p ~/openclaw-workspace/skills
cp -R ./skills/kwd-basic ~/openclaw-workspace/skills/
cp -R ./skills/kwd-form ~/openclaw-workspace/skills/
cp -R ./skills/kwd-search-news ~/openclaw-workspace/skills/
```

If you want to keep the repository in a different location, add `.../kuroko-webdriver/skills` to `skills.load.extraDirs` in your OpenClaw config.

### Skill Refresh Timing

OpenClaw usually snapshots skills at session start. In practice that means edits are picked up on the next session unless a watcher reloads them.

### Included Skills

- `kwd-basic`: standard page understanding, action, and verification flow
- `kwd-form`: form input, submit, and result verification
- `kwd-search-news`: search, shortlist, and detail-page news workflow
