# OpenClaw Plugin Design

This document describes the plugin and bridge design used to call Kuroko WebDriver (`kwd`) safely from OpenClaw.

The core design rule is simple: the plugin stays generic, while task-specific flows live in skills.

## Goals

- Expose `kwd` as a tool set that OpenClaw can call directly
- Keep the `kwd` core free from news-specific or domain-specific logic
- Express workflows such as news research and low-token browsing in skills
- Keep tool granularity suitable for OpenClaw permission control

## Architecture

```mermaid
flowchart LR
  A["OpenClaw"] --> B["kwd-openclaw plugin"]
  B --> C["kwd-openclaw bridge"]
  C --> D["kwd CLI"]
  D --> E["Chrome DevTools / Chrome"]
  A --> F["Skills"]
  F --> B
```

## Responsibilities

- OpenClaw
  - tool invocation, channel-level permission control, and skill application
- `extensions/kwd-openclaw`
  - tool registration
  - plugin config to environment mapping
  - optional exposure of mutating tools
- `kwd-openclaw`
  - input validation
  - `kwd` subprocess execution
  - response normalization
  - timeout handling and permission gates
- `kwd`
  - browser connection, page reads, actions, and built-in safety measures
- Skills
  - domain-specific flows such as news research or low-token browsing patterns

## Interface

### Transport

- one-shot JSON over stdio
- `describe` returns the tool catalog
- `call` accepts one request and returns one response

### Request

```json
{
  "request_id": "optional-id",
  "tool": "read_xpath",
  "input": {
    "xpath": "//main"
  }
}
```

### Response

```json
{
  "request_id": "optional-id",
  "tool": "read_xpath",
  "ok": true,
  "status": "ok",
  "url": "https://example.com",
  "title": "Example",
  "data": {
    "xpath": "//main",
    "node_count": 12,
    "nodes": []
  },
  "link_candidates": [
    {
      "text": "More",
      "href": "https://example.com/more",
      "xpath": "//a[1]"
    }
  ],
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

## Tool Surface

Keep the plugin surface close to generic browser capabilities.

| Tool | Role | Mutating |
|------|------|----------|
| `search` | navigate to a search results page | No |
| `goto` | navigate to a URL | No |
| `read_summary` | retrieve URL, title, and main container hints | No |
| `read_xpath` | read distilled DOM data within a scope | No |
| `extract_xpath` | extract minimal innerText | No |
| `capture_xpath` | capture a scoped PNG | No |
| `click` | click a target element | Yes |
| `type` | type into a target element | Yes |

## Input and Output Policy

### Success

- `ok=true`
- `status=ok` or `ok_with_wait_timeout`
- `url` and `title` may be backfilled with `read_summary`
- `data` contains tool-specific structured output

### Failure

- `ok=false`
- `status=denied | timeout | invalid_request | error`
- `error.code` may include:
  - `tool_denied`
  - `kwd_timeout`
  - `ambiguous_target`
  - `target_not_found`
  - `browser_unavailable`
  - `capture_limit_exceeded`
  - `invalid_arguments`
  - `kwd_failed`

## Safety Boundaries

### Enforced by the plugin layer

- subprocess timeouts
- input schema validation
- action tools disabled by default
- allow and deny lists
- structured normalization of `kwd` stderr

### Kept in `kwd`

- label resolution fail-safe behavior
- post-click waiting
- capture budgets
- browser connection safeguards

## Cost and Safety Expectations

### Cost

- Use `read_summary` for low-cost post-action confirmation
- Keep `capture_xpath` response payloads small; the OpenClaw plugin attaches the image without exposing its local path to the model
- Prefer `read_xpath` and `extract_xpath` so skills do not default to full-page reads

### Safety

- Enable action tools only with explicit `allowActions=true`
- Keep per-tool timeouts fixed to avoid long hangs
- Preserve `ok_with_wait_timeout` as an explicit status so OpenClaw can decide what to do next

## Current Implementation

The official OpenClaw plugin root in this repository is `extensions/kwd-openclaw`.

- manifest: `extensions/kwd-openclaw/openclaw.plugin.json`
- module: `extensions/kwd-openclaw/index.mjs`
- sample config: `extensions/kwd-openclaw/openclaw.config.sample.json`

This plugin:

1. loads the bridge tool catalog via `kwd-openclaw describe`
2. registers the returned tools with OpenClaw
3. forwards each tool call to `kwd-openclaw call`
4. maps plugin config into environment variables for bridge-side policy
5. exposes `skills/` so task-specific workflows can stay outside the core plugin

## Related Files

- bridge implementation: `plugins/openclaw-kwd`
- official plugin: `extensions/kwd-openclaw`
- OpenClaw config example: `extensions/kwd-openclaw/openclaw.config.sample.json`
- one-shot bridge example: `plugins/openclaw-kwd/openclaw-plugin.sample.json`

## Future Directions

### Minimal implementation

- `kwd-openclaw describe`
- `kwd-openclaw call`
- JSON bridge for the current tool surface
- timeout and error normalization
- mutating-tool gate

### Practical extensions

- easier install and link flows for real OpenClaw environments
- schema versioning for request and response payloads
- audit logs, request IDs, and channel-level policy controls
- a health-check tool similar to `doctor`

### Optional future ideas

- long-lived `serve` mode to reduce per-call process startup cost
- explicit `session_id` support for longer flows
- tighter integration with OpenClaw permission groups
- easier skill distribution
