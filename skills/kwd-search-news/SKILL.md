---
name: kwd-search-news
version: 0.1.0
description: 検索結果→上位抽出→詳細確認のニュース調査フロー（OpenClaw向け）
metadata:
  openclaw:
    requires:
      bins:
        - kwd
---

# 目的
ニュース調査タスクで、検索結果の抽出と詳細ページの確認を最小コストで行う。

# 使うべきタイミング
- 「最新ニュースを調べて」などの検索起点の調査
- 上位記事の見出し/要約をまとめたいとき

# 手順
1. `kwd search --engine google` で検索結果を開く
2. `kwd search-results` で `title/href/snippet/source` を JSON 取得する
3. 上位リンクを `kwd goto` で開く
4. `kwd read --summary` で `page_type` / `blocked` / `headline` / `published_at` を確認する
5. 記事本文は `read --xpath` で構造付き抽出
   - 例: `//main` `//article` `//div[@id='content']`
6. 要約だけなら `extract --xpath` に切り替える

# ルール
- 検索結果は `search-results` を優先し、href を推測しない
- `read --summary` で `page_type=article` かつ `blocked=false` を先に確認する
- 記事本文は **最小範囲**に絞る（見出し〜本文）
- 画像キャプチャは最後の手段
- 要約は **上位3件** に絞る（コスト優先）

# 失敗時の対処
- 検索結果が拾えない: `read --summary` で `blocked` / `page_type` を確認し、必要なら `read --xpath \"//body\"` で構造を見る
- 本文が取れない: `//main` `//article` `//div[@id='content']` を試す

# 参照
- 代表的なXPath候補は `REFERENCE.md` を参照する

# コマンド例
```bash
# 検索
kwd search "OpenClaw 最新 ニュース" --engine google

# 検索結果（構造化抽出）
kwd search-results --max-results 5

# 詳細ページへ
kwd goto "https://example.com/news"

# 記事可否の確認
kwd read --summary

# 本文抽出
kwd read --xpath "//main"
```
