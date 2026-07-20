# ドキュメント

English (canonical): [README.md](README.md)

この一覧は、日本語で利用判断、導入、安全な運用、検証根拠まで確認するための入口です。
英語版だけの補足資料には、その旨を明記しています。

## はじめに読む資料

- [使い方ガイド](usage.ja.md): Chrome の起動から `read`、`extract`、操作、capture まで
- [ユースケースと失敗パターン](usecases.ja.md): 向く作業、よくある失敗、復旧の進め方
- [Cost / Safety 指標](cost-safety.ja.md): 評価する数値と fail-safe の原則
- [検証方法](validation-methodology.ja.md): payload、token、モデルクレジットの主張を分けて読む方法
- [セキュリティポリシー](../SECURITY.ja.md): 脆弱性の報告と利用上の注意

## 連携と運用

- [Codex MCP 連携](codex-mcp.ja.md): stdio MCP server の登録、action opt-in、解除方法
- [OpenClaw 連携ガイド](openclaw.ja.md): skill と bridge を使う任意連携
- [プロジェクト運用](operations.ja.md): source-only beta の公開・保守方針
- [開発経緯](project-history.ja.md): 公開する判断と検証上の節目
- [貢献ガイド](../CONTRIBUTING.ja.md): 開発環境、PR、報告方法

## 英語版の補足資料

- [OpenClaw plugin / bridge 設計](openclaw-plugin.md)
- [OpenClaw prompt templates](openclaw-prompts.md)
- [OpenClaw operational checklist](openclaw-checklist.md)
- [Codex-first skill](../skills/kwd-codex/SKILL.md)

OpenClaw の詳細設計・prompt template・checklist は任意連携向けの技術資料です。
日常利用と公開ベータの安全性判断には、上の日本語資料から進められます。
