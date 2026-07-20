<p align="center">
  <img src="docs/assets/kwd-mark.svg" alt="kwd mark" width="72">
</p>

# Kuroko WebDriver (kwd)

English (canonical): [README.md](README.md)

**Kuroko WebDriver** は、AI エージェント向けブラウザ操作のための CLI セーフティレイヤーです。ローカルの Google Chrome に接続し、トークン効率のよい読み取り結果と fail-safe な操作経路を提供します。

## ベータ版について

- 現在のリリース系列はソースコードのみのベータ版です。ビルド済みバイナリ、Homebrew、npm などでの配布は行いません。
- 30ペアの Codex CLI 評価では、文書化した KWD フローのモデルクレジット消費を 12.43% 削減できました。この数値は評価時のモデル、料金、タスク、日付に固有であり、すべての環境での削減を保証するものではありません。詳細は [検証方法](docs/validation-methodology.ja.md) を参照してください。
- 対象はローカルの単一ユーザー環境です。専用 Chrome profile に cookie や site data が残る可能性があるため、普段のブラウジングや機密性の高いアカウントには使用しないでください。agent のツール承認を有効に保ち、利用前に [セキュリティポリシー](SECURITY.ja.md) を確認してください。
- 安定版までにコマンド、連携仕様、互換性が変更される可能性があります。

## 何がよいか

- `read`, `read --summary`, `extract` で軽量にページを理解できる
- `read --refs` と `--ref` で再探索コストを下げられる
- `--label` の曖昧一致拒否や操作後 diff で誤操作を減らせる
- `capture --max-bytes` と `--max-captures` で画像コストを制御できる

## できないこと

- ブラウザエンジンそのものではありません
- フル機能の E2E テストフレームワークではありません
- CAPTCHA、MFA、レート制限回避などは対象外です

## 前提

- ホストに Google Chrome が入っていること
- build / test には Docker 推奨
- ホストで直接 build する場合のみ Go `1.25.12`

## インストール

```bash
git clone https://github.com/takutechno/kuroko-webdriver.git
cd kuroko-webdriver
```

初回公開版は source-first です。Homebrew や prebuilt binary は後続対応とします。

## クイックスタート

Docker で build:

```bash
mkdir -p ./bin
docker build --target build -t kwd:build \
  --build-arg TARGET_OS=darwin \
  --build-arg TARGET_ARCH=arm64 .
docker create --name kwd-build kwd:build
docker cp kwd-build:/out/kwd ./bin/kwd
docker rm kwd-build
```

基本フロー:

```bash
./bin/kwd start --wait-ready-timeout 15s --retry 3
./bin/kwd goto https://example.com --wait load
./bin/kwd read --summary
./bin/kwd read --interactive-only --compact --max-depth 2 --refs
./bin/kwd extract --xpath "//main"
./bin/kwd capture --xpath "//main"
```

## 主要コマンド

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

より詳しい例は [docs/usage.ja.md](docs/usage.ja.md) を参照してください。

## Safety / Cost の原則

- 曖昧な `--label` は停止して推測操作を避けます
- button表示テキストを含む正確なaccessible labelなら、追加のDOM探索なしで安全に操作対象を指定できます
- `read --interactive-only --compact --max-depth` で token 出力を絞れます
- `read --refs` と `--ref` で再探索コストを減らせます
- `capture --max-bytes --max-captures --task-id` で画像コストを制御できます
- `click --wait-after` と `ok_with_wait_timeout` で操作後確認を明示できます
- `kwd start` は専用のローカル Chrome profile を使い、DevTools を loopback に限定します。agent と接続する前に [セキュリティポリシー](SECURITY.ja.md) を確認してください。

sandbox や CI では、最終タブと `--refs` の snapshot state の保存先として、書き込み可能な `KWD_STATE_DIR` を指定できます。

## ドキュメント

- 使い方: [docs/usage.ja.md](docs/usage.ja.md)
- Codex skill: [skills/kwd-codex/SKILL.md](skills/kwd-codex/SKILL.md)
- Cost / Safety 指標: [docs/cost-safety.ja.md](docs/cost-safety.ja.md)
- 検証方法: [docs/validation-methodology.ja.md](docs/validation-methodology.ja.md)
- ユースケースと失敗パターン: [docs/usecases.ja.md](docs/usecases.ja.md)
- OpenClaw 連携概要: [docs/openclaw.ja.md](docs/openclaw.ja.md)
- OpenClaw plugin / bridge 詳細: [docs/openclaw-plugin.md](docs/openclaw-plugin.md)（英語）
- Codex MCP 連携: [docs/codex-mcp.ja.md](docs/codex-mcp.ja.md)
- プロジェクト運用: [docs/operations.ja.md](docs/operations.ja.md)
- 開発経緯: [docs/project-history.ja.md](docs/project-history.ja.md)
- 貢献ガイド: [CONTRIBUTING.ja.md](CONTRIBUTING.ja.md)
- docs 一覧: [docs/README.ja.md](docs/README.ja.md)

## 開発

```bash
npm run test:codex
```

Docker-first のテスト入口を推奨します。実ブラウザ操作にはホスト側の Chrome が必要です。

## コントリビュート

[CONTRIBUTING.md](CONTRIBUTING.md) を参照してください。

## ライセンス

MIT License。詳細は [LICENSE](LICENSE) を参照してください。
