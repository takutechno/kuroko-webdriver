---
name: kwd-basic
version: 0.2.0
description: Kuroko WebDriverでページ理解→操作→検証を行う標準フロー（read/extract最適化）
metadata:
  openclaw:
    requires:
      bins:
        - kwd
---

# 目的
Kuroko WebDriver (kwd) を使って、ページを理解し、必要な操作を行い、結果を検証する。

# 使うべきタイミング
- ページ全体を把握しつつ、最小限の操作で目的を達成したいとき
- まずは安全に状況を読み取り、その後に操作したいとき

# 手順
1. **対象範囲の特定**: まず `read --xpath` で対象エリアを絞る
   - 例: `//main` `//form` `//ul[@id='results']`
2. **操作**: `click` / `type` を実行
3. **結果確認**: `read --xpath` で変化を検証
4. **テキスト抽出**: 必要なら `extract --xpath` に切り替える
5. **視覚確認**: UI確認が必要な場合のみ `capture --xpath`

# ルール
- まず **範囲を絞る**（`read --xpath` / `extract --xpath`）
- `interactive=true` の要素を優先して操作候補にする
- XPath が合わない場合は、**一度 `read` で再探索**する
- 画像全体のスクリーンショットは最後の手段

# 失敗時の対処
- 要素が見つからない: 対象範囲のXPathを広げて再探索する
- クリックが効かない: `--wait visible` で待機してから実行する
- 画面が更新されない: `read --xpath` で変化を確認し、必要なら再実行

# コマンド例
```bash
# 範囲指定で読む
kwd read --xpath "//ul[@id='ajax-item-main']/li[position()<=10]"

# クリック
kwd click --xpath "//a[@id='login']"

# 入力
kwd type --xpath "//input[@name='q']" --text "hello"

# 最小抽出
kwd extract --xpath "//ul[@id='ajax-item-main']/li[position()<=10]"

# 局所スクショ
kwd capture --xpath "//main"
```
