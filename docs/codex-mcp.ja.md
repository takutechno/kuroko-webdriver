# Codex MCP 連携

English (canonical): [codex-mcp.md](codex-mcp.md)

`kwd-openclaw` は Codex 用の stdio MCP server としても動作します。OpenClaw bridge と同じ tool catalog と safety policy を再利用します。

## Bridge binary を build する

```bash
go build -o bin/kwd-openclaw ./plugins/openclaw-kwd
```

## Codex へ登録する

```bash
codex mcp add kuroko-webdriver --env KWD_BIN="$PWD/bin/kwd" -- "$PWD/bin/kwd-openclaw" mcp
```

macOS で ChatGPT Desktop を使っており、`codex` が `PATH` にない場合は bundled CLI を明示します。

```bash
CODEX_BIN="/Applications/ChatGPT.app/Contents/Resources/codex"
"$CODEX_BIN" mcp add kuroko-webdriver --env KWD_BIN="$PWD/bin/kwd" -- "$PWD/bin/kwd-openclaw" mcp
```

MCP 設定を変えた後は、Codex session を再起動するか新しく開始してください。

## 操作権限と安全性

server は navigation と read の tool を既定で公開します。`click` と `type` は、server を `KWD_OPENCLAW_ALLOW_ACTIONS=true` で起動した場合だけ利用できます。

bridge は local executable path、command argument、capture file path を model へ返しません。`kwd start` が作る専用 Chrome profile を使い、個人用 browser profile へ接続したり DevTools port を loopback の外へ公開したりしないでください。

非対話の `codex exec` でも tool-call approval は通常どおり有効に保ちます。MCP browser action を自動化するためだけに、広い sandbox bypass を使わないでください。

## 登録を解除する

```bash
codex mcp remove kuroko-webdriver
```
