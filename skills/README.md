# Skills for Kuroko WebDriver

This `skills/` directory contains skills designed for Kuroko WebDriver (`kwd`).

`kwd-codex` is the recommended skill for Codex. The remaining skills can also be used from OpenClaw.

## Codex Setup

Copy the Codex skill into your local Codex skills directory, then start a new Codex session.

```bash
mkdir -p "${CODEX_HOME:-$HOME/.codex}/skills"
cp -R ./skills/kwd-codex "${CODEX_HOME:-$HOME/.codex}/skills/"
```

## Recommended OpenClaw Setup

```bash
mkdir -p ~/openclaw-workspace/skills
cp -R ./skills/kwd-basic ~/openclaw-workspace/skills/
cp -R ./skills/kwd-form ~/openclaw-workspace/skills/
cp -R ./skills/kwd-search-news ~/openclaw-workspace/skills/
```

If you prefer to keep the repository elsewhere, add `.../kuroko-webdriver/skills` to `skills.load.extraDirs` in your OpenClaw config.

## Included Skills

- `kwd-codex`: Codex-first safe inspect, action, and verification workflow
- `kwd-basic`: standard page understanding, action, and verification flow
- `kwd-form`: form input, submission, and result confirmation
- `kwd-search-news`: search, shortlist, and detail-page news workflow

## Operating Rules

- Prefer scoped `read --xpath` and `extract --xpath`
- Split search and detail-page work into separate steps
- Use `capture --xpath` only when visual confirmation is actually needed
