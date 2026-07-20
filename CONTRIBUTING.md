# Contributing to Kuroko WebDriver

日本語: [CONTRIBUTING.ja.md](CONTRIBUTING.ja.md)

Thanks for helping improve `kwd`.

## Development setup

- Google Chrome is required for host-side browser operation
- Docker is the recommended way to build and test
- Go `1.25.12` is only needed when you choose host-side builds instead of Docker

## First steps

```bash
git clone https://github.com/takutechno/kuroko-webdriver.git
cd kuroko-webdriver
npm run test:codex
```

`npm run test:codex` is the canonical test entrypoint. It prefers Docker and falls back to local Go only when Docker is unavailable.

## Contribution expectations

- Keep Cost/Safety as the top priority
- Prefer root-cause fixes over one-off patches
- Update `README.md` and `SPECIFICATION.md` when CLI behavior changes
- Add or extend tests for behavior changes whenever practical

## Pull requests

- Describe the user-visible impact and any Cost/Safety tradeoff
- Include the verification steps you ran
- Mention limits or follow-up work if the change is intentionally partial
- Keep unrelated refactors separate from behavioral changes

## Reporting issues

- Use GitHub Issues for bugs, questions, and feature requests
- Use the security process in `SECURITY.md` for sensitive vulnerabilities
