# OpenClaw 連携ガイド

English (canonical): [openclaw.md](openclaw.md)

OpenClaw 対応は optional です。このガイドでは、OpenClaw を repo の主役にしすぎず、低コスト運用と bundled skills / bridge の使い方に絞って説明します。

## 低コスト運用の基本

1. できるだけ小さい範囲から始める
   - まずは `read --xpath --interactive-only --compact` または `extract --xpath`
   - 同じ要素を後で再利用したいときだけ `--refs` を付ける
2. 検索結果ページと詳細ページを分けて扱う
   - 検索結果は `extract` で軽く拾う
   - 詳細ページは必要な範囲にだけ `read --xpath` を使う
3. interactive な候補を優先する
   - `interactive=true` を最初の絞り込み条件にする
   - `click`, `type`, `capture`, `extract --ref` の前に `read --interactive-only --compact --refs` を使う
4. 画像確認は局所化する
   - 本当に必要な範囲だけ `capture --xpath` を使う
5. 段階的に fallback する
   - まず read で範囲を特定し、次に extract で最小テキストを取る

## 典型的な低コストフロー

1. `kwd search` と `kwd extract --xpath` で検索結果リストを取る
2. 上位数件だけ詳細確認する
3. 各詳細ページでは `kwd read --xpath --compact` で必要範囲だけ読む
4. 構造化された出力を使って要約や比較を行う

## プロンプトの型

OpenClaw に次のような指示を渡すと、低コスト経路に乗せやすくなります。

```text
次のルールで進めてください。
- 検索結果は extract を優先し、上位3件だけ残す
- 詳細ページは read --xpath --compact で本文範囲のみ読む
- 繰り返し使うボタンや入力欄は read --refs の ref を再利用する
- スクリーンショットは最後の手段にする
```

追加例は `docs/openclaw-prompts.md`、運用チェックは `docs/openclaw-checklist.md`、plugin / bridge 設計は `docs/openclaw-plugin.md` を参照してください。

## Skills とワークスペース設定

OpenClaw から `kwd` を直接呼ぶときは、`plugins/openclaw-kwd/` の bridge を使います。

OpenClaw は通常 `<workspace>/skills` を優先します。この repo の `skills/` は OpenClaw ワークスペースへコピーするか、追加の skills directory として登録する前提です。

```text
./skills/
  kwd-basic/
    SKILL.md
  kwd-form/
    SKILL.md
```

### 推奨セットアップ

```bash
mkdir -p ~/openclaw-workspace/skills
cp -R ./skills/kwd-basic ~/openclaw-workspace/skills/
cp -R ./skills/kwd-form ~/openclaw-workspace/skills/
cp -R ./skills/kwd-search-news ~/openclaw-workspace/skills/
```

repo を別の場所に置く場合は、OpenClaw 設定の `skills.load.extraDirs` に `.../kuroko-webdriver/skills` を追加します。

### Skills の反映タイミング

OpenClaw は通常、セッション開始時に skills をスナップショットします。watcher がない限り、編集内容は次のセッションで反映されます。

### 収録 skill

- `kwd-basic`: ページ理解、操作、検証の標準フロー
- `kwd-form`: フォーム入力、送信、結果確認
- `kwd-search-news`: 検索、候補抽出、詳細確認のニュース調査フロー
