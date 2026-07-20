# kwd-openclaw OpenClaw plugin

`extensions/kwd-openclaw` is the **thin OpenClaw plugin layer** for Kuroko WebDriver.

- OpenClaw plugin: registers tools and exposes plugin config
- `kwd-openclaw` bridge: executes `describe` / `call`
- `kwd` core: performs actual browser automation
- `skills/`: keep task-specific flows such as news research

## Files

- `extensions/kwd-openclaw/openclaw.plugin.json`
- `extensions/kwd-openclaw/index.mjs`
- `extensions/kwd-openclaw/openclaw.config.sample.json`

## What it does

- Loads the tool catalog from `kwd-openclaw describe`
- Registers the exposed tools as OpenClaw agent tools
- Delegates every execution to `kwd-openclaw call`
- Passes plugin config to the bridge via environment variables
- Publishes the repo `skills/` directory through the plugin manifest

The plugin intentionally does **not** implement browser logic itself.

## Exposed tools

- `search`
- `ensure_tab`
- `new_tab`
- `reset_to_blank`
- `search_results`
- `goto`
- `read_summary`
- `read_xpath`
- `extract_xpath`
- `capture_xpath`
- `click`
- `type`

`click` and `type` are registered as optional tools so that OpenClaw `tools.allow` or `agents.*.tools.allow` can opt into them explicitly.

`read_xpath` can request `interactive_only / compact / max_depth / refs`, and the follow-up tools can consume `ref` values from `read --refs` style snapshots.

When a call explicitly sets `tab`, prefer `tab_fallback=first` or a preceding `ensure_tab` step to reduce state drift.

## Config

The plugin config schema accepts:

- `kwdBin`
- `bridgeBin`
- `allowActions` (既定: `false`)
- `allowedTools`
- `deniedTools`
- `captureDir`

These are translated to bridge env vars:

- `KWD_BIN`
- `KWD_OPENCLAW_ALLOW_ACTIONS`
- `KWD_OPENCLAW_ALLOWED_TOOLS`
- `KWD_OPENCLAW_DENIED_TOOLS`
- `KWD_OPENCLAW_CAPTURE_DIR`

## Local enable flow

1. Build the binaries.

```bash
go build -o ./bin/kwd .
go build -o ./bin/kwd-openclaw ./plugins/openclaw-kwd
```

2. Start Chrome through `kwd`.

```bash
./bin/kwd start
```

3. Add the plugin path to OpenClaw config.

```json
{
  "plugins": {
    "load": {
      "paths": [
        "<repo-root>/extensions/kwd-openclaw"
      ]
    },
    "allow": ["kwd-openclaw"],
    "entries": {
      "kwd-openclaw": {
        "enabled": true,
        "config": {
          "bridgeBin": "<repo-root>/bin/kwd-openclaw",
          "kwdBin": "<repo-root>/bin/kwd",
          "allowActions": false,
          "captureDir": "/tmp/kwd-openclaw-captures"
        }
      }
    }
  }
}
```

4. Allow the read-only tools globally, or allow the whole plugin / mutating tools only on specific agents.

```json
{
  "tools": {
    "allow": [
      "search",
      "goto",
      "read_summary",
      "read_xpath",
      "extract_xpath",
      "capture_xpath"
    ]
  },
  "agents": {
    "browser": {
      "tools": {
        "allow": ["kwd-openclaw", "click", "type"]
      }
    }
  }
}
```

## Skills

The plugin manifest exposes `../../skills`, so when this plugin is loaded directly from the repo checkout, OpenClaw can also discover:

- `skills/kwd-basic/SKILL.md`
- `skills/kwd-form/SKILL.md`
- `skills/kwd-search-news/SKILL.md`

If you later copy only this plugin directory outside the repo, update the `skills` path in the manifest or copy the `skills/` directory alongside it.

## Smoke check

Before wiring OpenClaw config, verify the bridge still responds:

```bash
./bin/kwd-openclaw describe
printf '{"tool":"read_summary","input":{}}\n' | ./bin/kwd-openclaw call
```

Once that works, enabling the plugin is mostly an OpenClaw config step.
