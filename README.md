<p align="center">
  <img src="docs/assets/kwd-mark.svg" alt="kwd mark" width="72">
</p>

# Kuroko WebDriver (kwd)

日本語: [README.ja.md](README.ja.md)

**Kuroko WebDriver** is a CLI safety layer for AI browser automation. It connects to a local Google Chrome instance, returns token-efficient page data, and executes actions with fail-safe defaults.

## Beta Status

- The current release line is a source-only beta. Prebuilt binaries, Homebrew, npm, and other package-manager distributions are not provided.
- A 30-pair Codex CLI evaluation measured 12.43% lower model-credit consumption for the documented KWD workflow. This is specific to the tested model, rates, task corpus, and date; it is not a universal savings guarantee. See [the validation methodology](docs/validation-methodology.md).
- The beta supports local, single-user use. Its dedicated Chrome profile may retain cookies and site data, so do not use personal browsing sessions or sensitive accounts. Keep agent tool approvals enabled and read [SECURITY.md](SECURITY.md) before use.
- Commands, integrations, and compatibility may change before a stable release.

## Why kwd

- AI-oriented output with compact `read`, `read --summary`, and scoped `extract`
- Low-cost reusable refs with `read --refs` and `click/type/extract/capture --ref`
- Safer actions with label-based resolution, ambiguity rejection, and post-action diff output
- Bounded visual verification with `capture --max-bytes` and `--max-captures`

## What kwd does not do

- It is not a browser engine.
- It is not a full end-to-end test framework.
- It does not bypass CAPTCHA, MFA, rate limits, or other manual trust checks.

## Requirements

- Google Chrome on the host machine
- Docker recommended for build and test
- Go `1.25.12` only if you build directly on the host

## Installation

```bash
git clone https://github.com/takutechno/kuroko-webdriver.git
cd kuroko-webdriver
```

This project is currently source-first. Homebrew, prebuilt binaries, and package-manager distribution are intentionally out of scope for the initial public release.

## Quickstart

Build with Docker:

```bash
mkdir -p ./bin
docker build --target build -t kwd:build \
  --build-arg TARGET_OS=darwin \
  --build-arg TARGET_ARCH=arm64 .
docker create --name kwd-build kwd:build
docker cp kwd-build:/out/kwd ./bin/kwd
docker rm kwd-build
```

Run a basic flow:

```bash
./bin/kwd start --wait-ready-timeout 15s --retry 3
./bin/kwd goto https://example.com --wait load
./bin/kwd read --summary
./bin/kwd read --interactive-only --compact --max-depth 2 --refs
./bin/kwd extract --xpath "//main"
./bin/kwd capture --xpath "//main"
```

## Key Commands

```bash
./bin/kwd start
./bin/kwd goto https://example.com --wait load
./bin/kwd search "OpenAI" --engine google
./bin/kwd read --summary
./bin/kwd read --interactive-only --compact --max-depth 2 --refs
./bin/kwd click --label "Submit"
./bin/kwd type --xpath "//input[@name='q']" --text "hello"
./bin/kwd extract --xpath "//article"
./bin/kwd capture --xpath "//main"
```

More examples: [docs/usage.md](docs/usage.md)

## Safety And Cost Principles

- Ambiguous `--label` actions stop instead of guessing.
- Exact accessible labels, including button text, can target actions without a separate DOM discovery round.
- `read --interactive-only --compact --max-depth` keeps token output small.
- `read --refs` plus `--ref` avoids repeated target discovery.
- `capture --max-bytes --max-captures --task-id` bounds image cost.
- `click --wait-after` and `ok_with_wait_timeout` keep post-action checks explicit.
- `kwd start` uses a dedicated local Chrome profile and binds DevTools to loopback. See [SECURITY.md](SECURITY.md) before connecting it to an agent.

For sandboxed or CI use, set `KWD_STATE_DIR` to a writable directory to store the last-tab and `--refs` snapshot state.

## Documentation

- Usage guide: [docs/usage.md](docs/usage.md)
- Codex skill: [skills/kwd-codex/SKILL.md](skills/kwd-codex/SKILL.md)
- Cost and safety metrics: [docs/cost-safety.md](docs/cost-safety.md)
- OpenClaw integration overview: [docs/openclaw.md](docs/openclaw.md)
- OpenClaw plugin and bridge details: [docs/openclaw-plugin.md](docs/openclaw-plugin.md)
- Codex MCP integration: [docs/codex-mcp.md](docs/codex-mcp.md)
- Project operations: [docs/operations.md](docs/operations.md)
- Project history: [docs/project-history.md](docs/project-history.md)
- Full docs index: [docs/README.md](docs/README.md)

## Development

```bash
npm run test:codex
```

The Docker-first test entrypoint is the recommended validation path. Host-side Chrome is still required for real browser automation.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md).

## License

MIT License. See [LICENSE](LICENSE).
