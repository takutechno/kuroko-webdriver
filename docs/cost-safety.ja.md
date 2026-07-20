# Cost と Safety の指標

これらの指標を使って `kwd` の変更を評価します。

English (canonical): [cost-safety.md](cost-safety.md)

## Cost 指標

- `cost_per_successful_task`: 成功したタスク 1 件あたりの総コスト
- `retry_count_p50/p95`: タスクごとの retry 回数
- `token_bytes_total`: JSON 出力の総サイズ。`bytes / 4` は粗い token 推定値です
- `model_tokens_total`: model runtime が報告する実際の input と output token の合計
- `task_duration_p50/p95`: タスク完了までの時間
- `capture_bytes_total`: screenshot 出力の総サイズ
- `capture_rate`: `capture` を使ったタスクの割合

## Safety 指標

- `ambiguous_target_reject_rate`: fail-safe な経路で曖昧な対象を拒否した割合
- `unsafe_action_block_rate`: 安全でない操作を block した割合
- `wrong_target_incident_count`: 意図しない要素を操作した件数
- `wait_timeout_rate`: 操作後 wait の timeout 割合
- `cross_context_misop_count`: iframe など別 browsing context が原因の誤操作件数

## 評価の原則

- 機能を追加するときは、これらの指標への期待効果と起こり得る回帰を示します。
- Cost は単一ステップの成功ではなく、retry を含むタスク全体の完了で評価します。
- `bytes / 4` は payload の代理指標です。model token の主張には、paired runtime usage を使います。
- 安全性が不明なときは、既定で fail-safe な挙動を選びます。

release gate と A/B 記録の形式は、[検証方法](validation-methodology.ja.md) を参照してください。
