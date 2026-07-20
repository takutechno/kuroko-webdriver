# ニュース検索の推奨XPath

## 検索結果（候補）

- `//a`（最も広い。まずはこちらから候補抽出）
- `//div[@id='search']//a`
- `//main//a`

## 記事本文（候補）

- `//main`
- `//article`
- `//div[@id='content']`
- `//div[contains(@class,'content')]`
