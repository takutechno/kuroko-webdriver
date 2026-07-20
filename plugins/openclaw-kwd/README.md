# kwd-openclaw

`kwd-openclaw` is the bridge that lets OpenClaw call `kwd` as a generic browser automation tool.

News-specific flows do not live in the bridge. They stay in `skills/`, where workflows can remain task-specific without changing the core browser tool surface.

## Goals

- Expose generic browser capabilities through the plugin layer
- Keep task-specific logic such as news research and low-token browsing in skills
- Avoid embedding domain workflows into the `kwd` core
- Return JSON responses that OpenClaw can process safely

## Build

```bash
go build -o ./bin/kwd-openclaw ./plugins/openclaw-kwd
```

## Basic Usage

### Get the tool catalog

```bash
./bin/kwd-openclaw describe
```

`describe` returns the exposed tools, default timeouts, input schema, and environment-controlled policy settings as JSON.

### Call one tool

```bash
cat <<'EOF' | ./bin/kwd-openclaw call
{
  "tool": "read_summary",
  "input": {}
}
EOF
```

```bash
cat <<'EOF' | ./bin/kwd-openclaw call
{
  "tool": "search_results",
  "input": {
    "max_results": 5
  }
}
EOF
```

```bash
cat <<'EOF' | ./bin/kwd-openclaw call
{
  "tool": "click",
  "input": {
    "label": "Search",
    "first_match": true,
    "wait_after": "dom-stable",
    "wait_timeout_ms": 8000
  }
}
EOF
```

## Exposed Tools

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

## Response Envelope

Every tool returns the same outer envelope.

```json
{
  "tool": "read_xpath",
  "ok": true,
  "status": "ok",
  "url": "https://example.com",
  "title": "Example",
  "data": {},
  "link_candidates": [],
  "warnings": [],
  "error": null,
  "meta": {
    "category": "read",
    "mutating": false,
    "timeout_ms": 30000,
    "duration_ms": 42,
    "response_at_utc": "2026-03-21T12:34:56Z"
  }
}
```

`read_summary` can return fields such as `page_type`, `blocked`, `block_reason`, `headline`, `published_at`, `published_at_raw`, `published_at_confidence`, and `text_preview`.

`search_results` returns structured items such as `title`, `href`, `domain`, `snippet`, `source`, and `published_at`. The `search` tool also supports `news=true` and may attach structured result items to `data.search_results`.

`read_xpath` accepts `interactive_only`, `compact`, `max_depth`, and `refs`. When `refs=true`, the payload includes `snapshot_id` and node-level `ref` values. `extract_xpath`, `capture_xpath`, `click`, and `type` accept `ref`, so a later step can reuse the same target without regenerating XPath.

The bridge uses these status values:

- `ok`
- `ok_with_wait_timeout`
- `denied`
- `timeout`
- `invalid_request`
- `error`

## Safety and Operations

### Permission control

You can control bridge behavior through environment variables.

- `KWD_OPENCLAW_ALLOW_ACTIONS=true`
  - explicitly enables `click` and `type` (disabled by default)
- `KWD_OPENCLAW_ALLOWED_TOOLS=read_summary,read_xpath,extract_xpath`
  - explicit allow list
- `KWD_OPENCLAW_DENIED_TOOLS=capture_xpath`
  - explicit deny list

### Stability

- Each tool launches `kwd` as a subprocess with a fixed timeout
- Failures return structured `stderr`, `exit_code`, and `error.code`
- Explicit tab mismatches return `available_tabs`, `requested_tab`, and `recoverable=true`
- `tab_fallback=first` only falls back to `tab=0`
- `OK_WITH_WAIT_TIMEOUT` is normalized to `status=ok_with_wait_timeout`
- After mutating actions, the bridge may run `kwd read --summary` to backfill `url` and `title`

### Capture policy

- `capture_xpath` keeps local file paths internal; the OpenClaw plugin attaches the PNG without returning its path to the model
- `KWD_OPENCLAW_CAPTURE_DIR` can pin the capture directory
- `task_id` and `max_captures` are passed through directly; the bridge owns the budget file path

## Sample Config

The repository includes `plugins/openclaw-kwd/openclaw-plugin.sample.json` as a proof-of-concept example because OpenClaw-side schema details may vary by environment.

The core pattern stays the same:

- use `describe` to load the tool catalog
- send one JSON request per `call`

## Responsibility Split

- plugin layer: expose generic `kwd` browser capabilities to OpenClaw
- skills: define task-specific workflows such as news research or low-token strategies
- `kwd` core: focus on Chrome control, reading, action execution, and safety measures
