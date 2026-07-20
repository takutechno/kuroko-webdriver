# セキュリティポリシー

English (canonical): [SECURITY.md](SECURITY.md)

## サポート対象

このリポジトリはベータ版です。セキュリティ修正は最新の `main` ブランチへ優先して適用します。

## セキュリティモデルと運用上の制限

- `kwd start` は専用 Chrome profile を作成し、DevTools を `127.0.0.1:9222` に限定します。このポートを SSH forwarding、container の port publish、network proxy で外部公開しないでください。
- 専用 profile には cookie や site data が残る可能性があります。普段のブラウジングや、接続した agent に意図して渡せない情報を含むアカウントには使用しないでください。
- OpenClaw bridge と Codex MCP server は navigation と read を既定で許可します。`click` と `type` には `KWD_OPENCLAW_ALLOW_ACTIONS=true` の明示的な opt-in が必要です。GET request を副作用に使うサイトもあるため、通常の MCP tool approval は有効に保ってください。
- bridge response からはローカルの executable path、command arguments、capture path を除外します。capture と budget state は owner-only permission で保存されますが、画像自体は機密性のあるページ内容として扱い、不要になったら削除してください。
- `KWD_BIN`、`KWD_OPENCLAW_CAPTURE_DIR`、bridge の allow/deny 環境変数は信頼済みのローカル設定です。信頼できない prompt、web page、repository content から設定しないでください。

## サポート環境

ベータ版の対象はローカルの単一ユーザー開発環境です。複数ユーザーで共有する host と、remote 共有された DevTools instance は対象外です。

## 脆弱性の報告

- 機密性のない問題は GitHub Issue で報告してください。
- セキュリティ脆弱性の可能性がある場合は、repository で有効になっていれば GitHub Security Advisories / private vulnerability reporting を使用してください。
- private reporting がまだ使えない場合は、exploit の詳細を公開せず、GitHub を通じて maintainer に連絡してください。

説明、影響する command または workflow、再現手順、想定される影響、可能であれば緩和策を含めてください。secret exposure、arbitrary file access、command injection の可能性は public Issue に投稿しないでください。
