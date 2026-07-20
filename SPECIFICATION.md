# Kuroko WebDriver (kwd) 仕様書

## 概要

**Kuroko WebDriver** は、AIエージェントとローカルのGoogle Chromeインスタンス間のブリッジとして機能するCLIツールです。

---

## アーキテクチャ

| 項目 | 内容 |
|------|------|
| **言語** | Go 1.23.0+ |
| **コア技術** | Chromedp (Chrome DevTools Protocol) |
| **通信方式** | WebSocket経由でリモートデバッグポート (9222) に接続 |
| **CLIフレームワーク** | Cobra |

---

## CLIコマンド仕様

### `kwd --version`
ビルド済み CLI のバージョン文字列を表示。ビルド時に未埋め込みの場合は `dev` を返す。

### `kwd start`
Chrome をリモートデバッグモードで起動。

### `kwd goto <url>`
| フラグ | 説明 | デフォルト |
|--------|------|-----------|
| `--tab` | タブインデックス（省略時は直前タブ優先、`--tab 0` は先頭タブ） | (省略) |
| `--wait` | 待機モード (`load`, `networkidle`) | (なし) |

### `kwd search <query>`
| フラグ | 説明 | デフォルト |
|--------|------|-----------|
| `--engine` | 検索エンジン (`google`, `bing`, `perplexity`) | google |
| `--tab` | タブインデックス（省略時は直前タブ優先、`--tab 0` は先頭タブ） | (省略) |

### `kwd read`
| フラグ | 説明 | デフォルト |
|--------|------|-----------|
| `--tab` | タブインデックス（省略時は直前タブ優先、`--tab 0` は先頭タブ） | (省略) |
| `--xpath` | XPath で範囲指定（コスト削減） | (なし) |
| `--summary` | 軽量サマリを返す（URL/タイトル/iframe/主要コンテナ候補） | false |
| `--interactive-only` | interactive 要素だけ返す | false |
| `--compact` | 軽量 shape で返す | false |
| `--max-depth` | root からの深さ上限（0=無制限） | 0 |
| `--refs` | `snapshot_id` と node `ref` を付けて後続 `--ref` 用 state を保存 | false |

**出力形式:**
```json
[
  {
    "id": 1,
    "tag": "a",
    "text": "ログイン",
    "xpath": "//a[@id='login']",
    "interactive": true,
    "attributes": {
      "href": "/login",
      "aria-label": "...",
      "alt": "...",
      "title": "..."
    }
  }
]
```

### `kwd extract`
| フラグ | 説明 | デフォルト |
|--------|------|-----------|
| `--tab` | タブインデックス | 0 |
| `--xpath` | XPath で範囲指定（`--ref` と排他） | (なし) |
| `--ref` | `kwd read --refs` の node ref（`--xpath` と排他） | (なし) |
| `--max` | 1ノードあたり最大文字数 | 1000 |

**出力形式:**
```json
[
  {
    "text": "...",
    "xpath": "//ul[@id='ajax-item-main']/li[1]",
    "tag": "li"
  }
]
```

### `kwd capture`
| フラグ | 説明 | デフォルト |
|--------|------|-----------|
| `--full` | フルページスクリーンショット | false |
| `--output` | 出力ファイルパス | screenshot.png |
| `--tab` | タブインデックス | 0 |
| `--xpath` | XPath指定要素のみ（`--ref` と排他） | (なし) |
| `--ref` | `kwd read --refs` の node ref（`--xpath` と排他） | (なし) |
| `--fit-content` | 要素周辺余白+最小サイズで切り出し（`--xpath` / `--ref` 必須） | false |
| `--padding` | `--fit-content` の余白(px) | 16 |
| `--min-width` | `--fit-content` の最小幅(px) | 320 |
| `--min-height` | `--fit-content` の最小高(px) | 180 |
| `--dpr` | デバイスピクセル比（1.0-3.0） | 1.0 |
| `--max-bytes` | PNGサイズ上限（超過時エラー、0=無制限） | 0 |
| `--max-captures` | タスク/タブごとの capture 上限（`--task-id` 必須） | 0 |
| `--task-id` | `--max-captures` 用のタスク識別子 | (なし) |
| `--budget-file` | capture 上限管理用状態ファイル | `/tmp/kwd-capture-budget.json` |

### `kwd click`
| フラグ | 説明 | デフォルト |
|--------|------|-----------|
| `--xpath` | 要素のXPath（`--label` / `--ref` と排他） | (なし) |
| `--label` | ラベルテキストから要素解決（`--xpath` / `--ref` と排他） | (なし) |
| `--ref` | `kwd read --refs` の node ref（`--xpath` / `--label` と排他） | (なし) |
| `--label-contains` | `--label` を部分一致で解決 | false |
| `--first-match` | `--label` が複数一致時に先頭候補を採用 | false |
| `--tab` | タブインデックス | 0 |
| `--wait` | 待機モード (`visible`) | (なし) |
| `--wait-after` | クリック後待機 (`none`, `dom-stable`, `network-idle`, `selector:<css>`, `xpath:<xpath>`, `text-change:<text>`) | `none` |
| `--wait-timeout` | クリック後待機のタイムアウト | `5s` |
| `--wait-poll` | クリック後待機のポーリング間隔 | `250ms` |
| `--strict-wait` | クリック後待機timeout時に非0終了 | false |

`kwd click` の成功時出力:
- `OK | diff: ...`
- `--wait-after` timeout かつ `--strict-wait=false` の場合は `OK_WITH_WAIT_TIMEOUT | diff: ...`
- `--label` で複数候補に一致し `--first-match=false` の場合は、候補を表示してエラー終了（fail-safe）
- `--label` は `label[for]`、内包label、`aria-labelledby`、`aria-label`、button表示テキスト、button系inputのvalueを完全一致で解決する

### `kwd type`
| フラグ | 説明 | デフォルト |
|--------|------|-----------|
| `--xpath` | 要素のXPath（`--label` / `--ref` と排他） | (なし) |
| `--label` | ラベルテキストから要素解決（`--xpath` / `--ref` と排他） | (なし) |
| `--ref` | `kwd read --refs` の node ref（`--xpath` / `--label` と排他） | (なし) |
| `--label-contains` | `--label` を部分一致で解決 | false |
| `--first-match` | `--label` が複数一致時に先頭候補を採用 | false |
| `--text` | 入力テキスト (必須) | - |
| `--tab` | タブインデックス | 0 |

`kwd type` の成功時出力:
- `OK | diff: ...`

---

## OpenClaw bridge (`kwd-openclaw`)

OpenClaw 連携は `kwd` core へ用途別ロジックを入れず、**別 binary の bridge** で扱う。

| 項目 | 内容 |
|------|------|
| 実装場所 | `plugins/openclaw-kwd/` |
| 役割 | `kwd` CLI を subprocess で呼び、OpenClaw 向け JSON response に正規化 |
| transport | stdio one-shot JSON |
| 公開ツール | `search`, `ensure_tab`, `new_tab`, `reset_to_blank`, `search_results`, `goto`, `read_summary`, `read_xpath`, `extract_xpath`, `capture_xpath`, `click`, `type` |

### request 形式

```json
{
  "request_id": "optional-id",
  "tool": "goto",
  "input": {
    "url": "https://example.com",
    "wait": "load"
  }
}
```

### response 形式

```json
{
  "request_id": "optional-id",
  "tool": "goto",
  "ok": true,
  "status": "ok",
  "url": "https://example.com",
  "title": "Example Domain",
  "data": {},
  "link_candidates": [],
  "warnings": [],
  "error": null,
  "meta": {
    "category": "navigation",
    "mutating": false,
    "timeout_ms": 60000,
    "duration_ms": 123,
    "response_at_utc": "2026-03-21T12:34:56Z"
  }
}
```

### 安全制御

- `KWD_OPENCLAW_ALLOW_ACTIONS=true` を明示した場合のみ `click` / `type` を許可（既定は拒否）
- `KWD_OPENCLAW_ALLOWED_TOOLS` / `KWD_OPENCLAW_DENIED_TOOLS` で allow / deny 制御
- bridge 経由の URL は `http` / `https` / `about:blank` に限定
- `capture_xpath` の出力先と budget file は bridge 管理ディレクトリに固定
- bridge 応答は実行バイナリ、内部コマンド引数、キャプチャの絶対パスを返さない
- `kwd` の fail-safe と bridge の timeout / error normalization を併用

### ニュース収集向けの構造化補助

- `search_results`
  - 現在の検索結果ページから `title` / `href` / `domain` / `snippet` / `source` / `published_at` を JSON で返す
  - `include_domains` / `exclude_domains` / `prefer_domains` / `exclude_patterns` を受ける
- `read_xpath`
  - `interactive_only` / `compact` / `max_depth` / `refs` を受ける
  - `refs=true` の場合は `snapshot_id` 付き payload を返す
- `extract_xpath` / `capture_xpath` / `click` / `type`
  - `ref` を受けて `kwd read --refs` の結果を再利用できる
- `read_summary`
  - `page_type`
  - `blocked`
  - `block_reason`
  - `headline`
  - `published_at`
  - `published_at_raw`
  - `published_at_confidence`
  - `text_preview`
- `search`
  - `news=true` で Google News (`tbm=nws`) を明示指定できる
  - 検索直後に取得できた場合は `data.search_results` を補完する
- `ensure_tab`
  - 明示 `tab` が無い/ズレたときに `available_tabs` 付き recoverable error を返す
  - `create_if_missing=true` なら新規タブ作成で回復できる
- すべての `tab` 指定ツール
  - `tab_fallback=first` を指定した場合のみ out-of-range を `tab=0` へフォールバックする

## OpenClaw local plugin (`extensions/kwd-openclaw`)

OpenClaw へ local plugin として載せるための最後の接続レイヤを `extensions/kwd-openclaw/` に置く。

| 項目 | 内容 |
|------|------|
| 実装場所 | `extensions/kwd-openclaw/` |
| manifest | `openclaw.plugin.json` |
| module | `index.mjs` |
| 役割 | `kwd-openclaw describe/call` を橋渡しし、OpenClaw tool として公開 |
| skill 公開 | `../../skills` |

### plugin config

- `kwdBin`
- `bridgeBin`
- `allowActions`（既定: `false`）
- `allowedTools`
- `deniedTools`
- `captureDir`

### tool 公開ポリシー

- `search` / `goto` / `read_summary` / `read_xpath` / `extract_xpath` / `capture_xpath` は通常公開
- `click` / `type` は optional tool として登録し、OpenClaw `tools.allow` や `agents.*.tools.allow` で opt-in しやすくする
- plugin config 上の `allowedTools` / `deniedTools` / `allowActions` でも登録可否を絞れる

---

## 制限事項

| 制限事項 | 理由 |
|---------|------|
| reCAPTCHA / hCaptcha | 人間による認証が必要 |
| SMS / メール認証 | 外部サービス連携が必要 |
| 生体認証 | ハードウェア依存 |
| 画像CAPTCHA | 視覚的パズルの解決が必要 |
| 高頻度リクエスト | レート制限 |

---

## ライセンス
MIT License
