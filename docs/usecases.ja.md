# ユースケースと失敗パターン

English (canonical): [usecases.md](usecases.md)

## よくあるユースケース

- 検索結果から上位候補を取り出し、詳細ページを確認する
- フォームへ入力し、送信後の結果を確認する
- 人間が認証済みの session で、social や timeline 形式のサイトを移動する
- 複数ページにある商品などの構造化データを比較する

## 典型的な失敗パターン

- click 後の非同期更新が終わる前に次の操作へ進む
- 曖昧な label や壊れた XPath により、誤った要素を操作する
- iframe の内容を見落とし、探索を繰り返す
- `capture` を使い過ぎて token と時間の cost を増やす
- 同じ session で操作を並列実行し、`ERR_ABORTED` のような navigation failure を起こす

## 対応の進め方

- まず `read --summary` または範囲を絞った read でページ構造を把握します。
- 操作後は `wait-after` と diff 出力で状態を確認します。
- 曖昧な操作は推測せず停止します。
- `capture` は上限を付けた最後の手段にします。
