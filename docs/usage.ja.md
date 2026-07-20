# 使い方ガイド

English (canonical): [usage.md](usage.md)

このページは、top-level README に載せるには細かすぎる代表的なコマンド例を日本語でまとめたものです。

## Chrome を起動する

```bash
./bin/kwd start
./bin/kwd start --wait-ready-timeout 15s --retry 3 --retry-interval 1s
```

## ページへ移動する

```bash
./bin/kwd goto https://example.com
./bin/kwd goto https://example.com --wait load
./bin/kwd search "Golang" --engine google
```

## ページを読む

```bash
./bin/kwd read
./bin/kwd read --summary
./bin/kwd read --interactive-only --compact --max-depth 2 --refs
./bin/kwd read --xpath "//main" --interactive-only --compact --max-depth 2 --refs
```

後続の `--ref` 操作で同じ要素を再利用したいときは `--refs` を付けます。

## 最小テキスト抽出

```bash
./bin/kwd extract --xpath "//article"
./bin/kwd extract --ref "@rabc123-3"
./bin/kwd extract --xpath "//article" --max-chars 200 --max-nodes 5 --trim-whitespace --dedupe
```

## クリックと入力

```bash
./bin/kwd click --xpath "//button[@id='submit']"
./bin/kwd click --label "Submit"
./bin/kwd click --ref "@rabc123-1"
./bin/kwd click --xpath "//button[@id='submit']" --wait-after dom-stable

./bin/kwd type --xpath "//input[@name='q']" --text "hello"
./bin/kwd type --label "Search" --text "hello"
./bin/kwd type --ref "@rabc123-2" --text "hello"
```

## キャプチャ

```bash
./bin/kwd capture
./bin/kwd capture --full
./bin/kwd capture --xpath "//main"
./bin/kwd capture --ref "@rabc123-4"
./bin/kwd capture --xpath "//main" --dpr 2.0 --max-bytes 300000
./bin/kwd capture --xpath "//main" --task-id flow-001 --max-captures 1
```

## 診断

```bash
./bin/kwd doctor
```

## 関連ドキュメント

- Cost / Safety 指標: [cost-safety.ja.md](cost-safety.ja.md)
- OpenClaw 連携: [openclaw.ja.md](openclaw.ja.md)
- OpenClaw plugin / bridge: [openclaw-plugin.md](openclaw-plugin.md)
