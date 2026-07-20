# Changelog

All notable changes to this project will be documented in this file.

## [0.1.0-beta.4] - 2026-07-20

First source-only public beta candidate.

### Added
- Ref-based low-cost automation flow with `read --refs` and `click/type/extract/capture --ref`
- Lightweight `read` filters with `--interactive-only`, `--compact`, and `--max-depth`
- Minimal GitHub issue and pull request templates for OSS collaboration
- OpenClaw bridge and Codex MCP integrations with navigation and read tools enabled by default
- Reproducible payload, token, and model-credit evaluation tools and evidence

### Changed
- OpenClaw bridge and plugin docs now use repo-relative or `<repo-root>` examples instead of user-local absolute paths
- Benchmark helper scripts now derive the repository root dynamically instead of assuming a fixed local checkout path
- Public-facing docs now emphasize safety and cost-control guidance earlier in the onboarding flow
- The Go module and public documentation use `github.com/takutechno/kuroko-webdriver`
- OpenClaw action tools require explicit opt-in, and bridge URLs are limited to `http`, `https`, and exact `about:blank`

### Limitations
- Chrome must be available on the host for real browser operation
- CAPTCHA, MFA, biometric checks, and high-frequency automation remain out of scope
- The beta is source-only and supports local, single-user environments
- Interactive MCP cost savings have not yet been established by a paired evaluation
