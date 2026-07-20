# Codex MCP Integration

日本語: [codex-mcp.ja.md](codex-mcp.ja.md)

`kwd-openclaw` can also run as a stdio MCP server for Codex. It reuses the same tool catalog and safety policy as the OpenClaw bridge.

Build the bridge binary:

```bash
go build -o bin/kwd-openclaw ./plugins/openclaw-kwd
```

Register it with Codex:

```bash
codex mcp add kuroko-webdriver --env KWD_BIN="$PWD/bin/kwd" -- "$PWD/bin/kwd-openclaw" mcp
```

If `codex` is not on `PATH` on macOS with ChatGPT Desktop installed, use its bundled CLI explicitly:

```bash
CODEX_BIN="/Applications/ChatGPT.app/Contents/Resources/codex"
"$CODEX_BIN" mcp add kuroko-webdriver --env KWD_BIN="$PWD/bin/kwd" -- "$PWD/bin/kwd-openclaw" mcp
```

Restart or start a new Codex session after changing MCP configuration. The server exposes navigation and read tools by default. `click` and `type` remain unavailable unless the server is launched with `KWD_OPENCLAW_ALLOW_ACTIONS=true`.

The bridge does not return local executable paths, command arguments, or capture file paths to the model. Use the dedicated Chrome profile created by `kwd start`; do not connect the MCP server to a personal browser profile or expose its DevTools port beyond loopback.

For unattended `codex exec` runs, Codex may require tool-call approval. Keep normal approvals enabled; do not use a broad sandbox bypass merely to automate MCP browser actions.

Remove the server when it is no longer needed:

```bash
codex mcp remove kuroko-webdriver
```
