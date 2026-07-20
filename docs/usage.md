# Usage Guide

日本語: [usage.ja.md](usage.ja.md)

This page keeps the common command examples that are too detailed for the top-level README.

## Start Chrome

```bash
./bin/kwd start
./bin/kwd start --wait-ready-timeout 15s --retry 3 --retry-interval 1s
```

## Navigate

```bash
./bin/kwd goto https://example.com
./bin/kwd goto https://example.com --wait load
./bin/kwd search "Golang" --engine google
```

## Read Pages

```bash
./bin/kwd read
./bin/kwd read --summary
./bin/kwd read --interactive-only --compact --max-depth 2 --refs
./bin/kwd read --xpath "//main" --interactive-only --compact --max-depth 2 --refs
```

Use `--refs` when you want to reuse discovered elements with `--ref` in later commands.

## Extract Minimal Text

```bash
./bin/kwd extract --xpath "//article"
./bin/kwd extract --ref "@rabc123-3"
./bin/kwd extract --xpath "//article" --max-chars 200 --max-nodes 5 --trim-whitespace --dedupe
```

## Click And Type

```bash
./bin/kwd click --xpath "//button[@id='submit']"
./bin/kwd click --label "Submit"
./bin/kwd click --ref "@rabc123-1"
./bin/kwd click --xpath "//button[@id='submit']" --wait-after dom-stable

./bin/kwd type --xpath "//input[@name='q']" --text "hello"
./bin/kwd type --label "Search" --text "hello"
./bin/kwd type --ref "@rabc123-2" --text "hello"
```

## Capture

```bash
./bin/kwd capture
./bin/kwd capture --full
./bin/kwd capture --xpath "//main"
./bin/kwd capture --ref "@rabc123-4"
./bin/kwd capture --xpath "//main" --dpr 2.0 --max-bytes 300000
./bin/kwd capture --xpath "//main" --task-id flow-001 --max-captures 1
```

## Diagnose

```bash
./bin/kwd doctor
```

## Related Docs

- Cost and safety metrics: [cost-safety.md](cost-safety.md)
- OpenClaw integration: [openclaw.md](openclaw.md)
- OpenClaw plugin and bridge: [openclaw-plugin.md](openclaw-plugin.md)
