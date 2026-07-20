# Kuroko WebDriver への貢献

English (canonical): [CONTRIBUTING.md](CONTRIBUTING.md)

`kwd` の改善に協力いただきありがとうございます。

## 開発環境

- ホスト側で browser を操作するには Google Chrome が必要です
- build と test には Docker を推奨します
- Docker ではなくホストで build するときだけ Go `1.25.12` が必要です

## 最初の手順

```bash
git clone https://github.com/takutechno/kuroko-webdriver.git
cd kuroko-webdriver
npm run test:codex
```

`npm run test:codex` が正式な test entrypoint です。Docker を優先し、Docker が利用できない場合だけ local Go へ fallback します。

## 貢献時の期待

- Cost / Safety を最優先にします
- 一時的な patch より root cause の修正を選びます
- CLI の挙動を変える場合は `README.md` と `SPECIFICATION.md` を更新します
- 挙動を変える場合は、実用的な範囲で test を追加または拡張します

## Pull Request

- 利用者に見える影響と Cost / Safety の tradeoff を説明してください
- 実行した verification を記載してください
- 意図的に一部だけの変更なら、制限と follow-up を明記してください
- 無関係な refactor と挙動変更を分けてください

## Issue の報告

- bug、質問、feature request は GitHub Issues を使ってください
- 機微な脆弱性は [SECURITY.ja.md](SECURITY.ja.md) の手順で報告してください
