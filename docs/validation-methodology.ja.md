# 検証方法

この文書では、異なる証拠が必要な 3 種類の主張を分けます。

English (canonical): [validation-methodology.md](validation-methodology.md)

## 1. 機能に関する主張

主張: agent は `kwd` でページを理解し、意図した control を操作し、結果を確認できます。

決定論的な local workflow を実行します。

```bash
go build -o bin/kwd .
npm run bench:agent-payload -- /tmp/kwd-agent-eval
```

実行では次を満たす必要があります。

- release section の `READY-42` を見つける
- fresh ref を使って意図した input へ `ALPHA-7` を入力する
- fresh ref を使って意図した button を click する
- `Verification complete: ALPHA-7` を確認する
- 両 variant が `success=1` で終わる

これは workflow の regression test です。実際の model-token 削減を証明するものではありません。

## 2. Payload 効率に関する主張

同じ local workflow で、次を比較します。

- `baseline`: full-page `read`、full-body text extraction、full-page verification
- `optimized`: `read --summary`、ref 付きの scoped compact controls、targeted `extract`、scoped verification

`metrics.tsv` は JSON payload 総量と、明示的に概算である `bytes / 4` token 推定値を報告します。この結果は payload の回帰検出に使います。model-token の実測削減ではなく、payload 削減として説明してください。

## 3. Model-token に関する主張

model API または agent runtime が返す実際の usage field を使い、paired A/B evaluation を行います。

- model version、system prompt、task prompt、temperature、browser state、tool permission を固定する
- baseline と candidate の実行順を randomize する
- 両 variant に同じ success checker を使う
- 成功または上限到達までの retry と tool result をすべて含める
- raw HTML だけではなく、現実的な browser-tool baseline と比較する
- failure を記録し、success rate の報告から除外しない

local Codex CLI pilot では、空の output directory と再現可能な runner を使います。`five-shape-label-first-v4` protocol は、両 variant に同じ exact-label action と model に見える command boundary を与え、inspection と verification の payload strategy だけを変えます。既定は単一の `release-check` task であり、誤実行で大きな model run を始めないようにしています。

```bash
CODEX_MODEL=gpt-5.6-terra npm run bench:agent-model -- \
  --runs 3 --kwd-bin ./bin/kwd --outdir /tmp/kwd-agent-model-eval
```

5 種類の synthetic task shape を対象にした 1 pair corpus pilot は `--runs 1 --tasks all` で実行します。30 pair の release evaluation は task ごとに 6 run です。

```bash
CODEX_MODEL=gpt-5.6-terra npm run bench:agent-model -- \
  --runs 6 --tasks all --kwd-bin ./bin/kwd --outdir /tmp/kwd-agent-model-release
```

各 run を JSON object 1 行で保存します。

```json
{"task_id":"release-check","run_id":1,"variant":"kwd","success":true,"input_tokens":4200,"output_tokens":310,"cached_input_tokens":0,"retries":0,"duration_ms":2400}
```

必須 field は `task_id`、`run_id`、`variant`、`success`、`input_tokens`、`output_tokens`、`retries`、`duration_ms` です。続いて次を実行します。

```bash
node scripts/bench/agent_usage_eval.mjs runs.jsonl baseline kwd --enforce
```

token 削減は、両方が成功した matched pair だけから計算します。report は total input token と `input_tokens - cached_input_tokens` の両方を示します。後者は cached-token pricing が runtime に依存するため、診断用であり移植可能な cost 推定ではありません。success rate の変化はすべての matched pair を含みます。

一方の variant が失敗した場合でも `diagnostic_*_all_pair_*` field は調査用の token 差を示しますが、公開 token-reduction gate を満たす根拠にはなりません。これらの診断と合わせて `tokens_per_successful_task` と success rate を使います。

baseline は action の前後で full-page read を使います。candidate は targeted extraction を 1 回使い、厳密な post-click wait を model に見える verification として扱います。runner は各 variant 後に result element を独立して確認します。両 sequence は model に見える Node evaluation command を 1 回だけ使います。この command は各 `kwd` command を direct process argument で実行し、最初の failure で停止します。これにより shell quoting のばらつき、片方だけの static XPath 優位、片方だけの dynamic ref 選択、model round trip が payload 比較を支配する問題を避けます。

## 受け入れ gate

公開の token-efficiency 主張を出す前に、次の gate を使います。

- 少なくとも 5 種類の task shape で 30 paired run
- candidate の success rate が baseline より 2 percentage point を超えて低下しない
- 成功した pair で cached input token を含めた median total-token reduction が 5% 以上
- savings が少数の大きい page に限られないよう、p10 token reduction が正
- candidate の retry p95 が baseline より悪化しない
- model version、日付、task corpus、prompt、raw JSONL を公開する

total-token gate が payload gate より低いのは、Codex CLI が各独立 invocation で大きな固定の system/context allocation（cached input を含む）を報告し、`kwd` はこれを減らせないためです。そのためこの gate は task 間で一貫した whole-run saving を求め、別の決定論的 payload benchmark で大きな browser-data 削減を監視します。

## 2026-07-18 の結果

`five-shape-label-first-v4` protocol は、low reasoning effort の `gpt-5.6-terra` で release gate を通過しました。

- 5 種類の local task shape、30 paired run。両 variant とも 30/30 成功
- median whole-run token reduction: 6.73%、p10: 6.55%
- success-rate delta と retry p95 regression はなし
- baseline total token: 1,018,974。KWD total token: 951,035

run ごとの usage record は [2026-07-18-codex-terra-v4.jsonl](benchmarks/2026-07-18-codex-terra-v4.jsonl) です。

この結果は、この Codex CLI protocol における end-to-end token reduction を実測した根拠です。すべての model runtime や page shape で同じ割合になるとは主張しません。

## Cost の計算

計測日に有効な model または Codex credit rate を使います。input、cached input、output には別の rate があるため、total-token reduction だけは cost estimate ではありません。cost evaluator は rate と単位を明示します。

```bash
node scripts/bench/agent_cost_eval.mjs docs/benchmarks/2026-07-18-codex-terra-v4.jsonl \
  --input-per-million INPUT_USD \
  --cached-input-per-million CACHED_INPUT_USD \
  --output-per-million OUTPUT_USD
```

この command は matched successful pair から各 variant の total cost と savings を報告します。結果の単位は、USD や Codex credit など渡した rate と同じ単位です。Codex plan credit と API rate は変わり得るため、rate snapshot も証拠の一部として扱います。CLI usage field 単独では移植可能なドル換算にはなりません。

### 2026-07-18 の Codex credit 結果

公開されていた `gpt-5.6-terra` の rate（input 62.5 credit、cached-input 6.25 credit、output 375 credit / 100 万 token）を使うと、30 successful pair の結果は次のとおりです。

- baseline: `16.544675` credits
- KWD: `14.487388` credits
- savings: `2.057288` credits（`12.43%`）

rate snapshot は 2026-07-18 時点の OpenAI [Codex rate card](https://help.openai.com/en/articles/20001106-codex-rate-card) に基づきます。これは文書化した KWD CLI evaluation protocol を測定したもので、interactive MCP evaluation はまだ対象外です。

### 2026-07-18 の interactive MCP pilot

interactive Codex MCP path では、low reasoning effort の `gpt-5.6-terra` で read-only task を 1 件完了しました。local retention-policy fixture を開き、`new_tab` と `read_summary` で `45 days` と `Trust Team` を返しました。

- input: `226,233` tokens（`205,568` cached）
- output: `758` tokens
- 同じ Terra rate による推定消費: `2.860613` credits
- 初回の `goto` call は CLI により cancel されましたが、model は `new_tab` で回復しました

raw record は [2026-07-18-codex-mcp-terra-read.jsonl](benchmarks/2026-07-18-codex-mcp-terra-read.jsonl) です。この結果は native MCP path と task あたりの credit consumption を確認するものですが、candidate-only の 1 件の pilot であり、MCP 固有の savings rate を示すものではありません。

公開上の主張では範囲を保ちます。文書化した Codex CLI protocol は whole-run token reduction と model-credit savings の両方を測定しました。一方で interactive MCP path は candidate 側の pilot だけで、paired savings の結果はありません。
