# Project History

日本語: [project-history.ja.md](project-history.ja.md)

Kuroko WebDriver began as a local Chrome CDP command-line tool for AI browser automation. Its public beta focuses on a simple promise: keep browser operations inspectable, bounded, and less expensive for agents.

## Design milestones

- The command surface added navigation, reading, extraction, interaction, capture, and tab selection around a dedicated local Chrome profile.
- Cost and safety became the primary design constraints. Ambiguous label actions stop, capture output is budgeted, and action results include explicit post-action evidence.
- Scoped reads and reusable refs were added to avoid repeated full-page discovery. Stale refs are rejected after page state changes.
- OpenClaw and Codex MCP integrations were added with read and navigation available by default. Mutating actions require explicit opt-in.

## Evidence milestones

- A deterministic local workflow measured a 98.4% reduction in browser payload between a full-page baseline and the scoped/ref workflow.
- A 30-pair Codex CLI evaluation across five local task shapes measured a 6.73% median whole-run token reduction, with a 6.55% p10 reduction and no success-rate regression.
- Using the documented rate snapshot for that evaluation, the paired workflow measured 12.43% lower model-credit consumption.

These measurements describe the documented protocol, model, task corpus, rates, and dates in [validation-methodology.md](validation-methodology.md). They are evidence for the beta, not a universal guarantee for every model, page, or runtime.

## Public release model

The public repository starts from a reviewed, historyless source snapshot. Private development history remains private so that agent rules, local operating details, and personal identifiers are not released accidentally. Meaningful public decisions and evidence are recorded in this document, the changelog, and the public documentation.
