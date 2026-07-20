---
name: kwd-form
version: 0.2.0
description: フォーム入力→送信→結果確認に特化したフロー（read/extract最適化）
metadata:
  openclaw:
    requires:
      bins:
        - kwd
---

# 目的
フォーム入力と送信を確実に行い、結果ページまたはメッセージを検証する。

# 使うべきタイミング
- 検索フォーム、ログイン、問い合わせなどの入力が必要なとき
- 入力後の結果確認が重要なとき

# 手順
1. `read --xpath` で入力欄と送信ボタンを特定
   - 例: `//form` `//input` `//button`
2. `type` で入力
3. `click` で送信
4. `read --xpath` / `extract --xpath` で結果を確認
5. 必要なら `capture --xpath` で局所確認

# ルール
- 入力欄は `placeholder` や `aria-label` を優先して判定する
- 送信後は必ず `read --xpath` で状態変化を確認する
- テキスト確認だけでよい場合は `extract --xpath` に切り替える
- 失敗時は `read` からやり直して XPath を更新する

# 失敗時の対処
- 入力欄が見つからない: `read --xpath "//form"` で範囲を広げる
- 送信後に反応がない: `--wait visible` を付けてクリックを再実行

# コマンド例
```bash
# 事前に読む（範囲指定）
kwd read --xpath "//form"

# 入力
kwd type --xpath "//input[@name='email']" --text "user@example.com"
kwd type --xpath "//input[@name='password']" --text "********"

# 送信
kwd click --xpath "//button[@type='submit']"

# 結果確認
kwd extract --xpath "//main"
```
