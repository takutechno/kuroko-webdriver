# Validation Methodology

日本語: [validation-methodology.ja.md](validation-methodology.ja.md)

This document separates three claims that require different evidence.

## 1. Functional claim

Claim: an agent can understand a page, operate the intended controls, and verify the result with `kwd`.

Run the deterministic local workflow:

```bash
go build -o bin/kwd .
npm run bench:agent-payload -- /tmp/kwd-agent-eval
```

The run must:

- find `READY-42` in the release section;
- type `ALPHA-7` into the intended input using a fresh ref;
- click the intended button using a fresh ref;
- verify `Verification complete: ALPHA-7`;
- finish with `success=1` for both variants.

This is a regression test for the workflow. It does not prove real model-token savings.

## 2. Payload-efficiency claim

The same local workflow compares:

- `baseline`: full-page `read`, full-body text extraction, and full-page verification;
- `optimized`: `read --summary`, scoped compact controls with refs, targeted `extract`, and scoped verification.

`metrics.tsv` reports the total JSON payload and an explicitly approximate `bytes / 4` token estimate. Use this result to detect payload regressions. Describe it as payload reduction, not measured model-token reduction.

## 3. Model-token claim

Use a paired A/B evaluation with actual usage fields returned by the model API or agent runtime.

- Keep model version, system prompt, task prompt, temperature, browser state, and tool permissions fixed.
- Randomize whether the baseline or candidate runs first.
- Use the same success checker for both variants.
- Include retries and all tool results until the task succeeds or reaches its limit.
- Compare a realistic browser-tool baseline, not only raw HTML.
- Record failures; do not discard them from success-rate reporting.

For a local Codex CLI pilot, use the reproducible runner with an empty output directory. Its `five-shape-label-first-v4` protocol gives both variants the same exact-label actions and one fail-fast model-visible command boundary, and changes only the inspection and verification payload strategy. The default remains the single `release-check` task so an accidental invocation does not start a large model run:

```bash
CODEX_MODEL=gpt-5.6-terra npm run bench:agent-model -- \
  --runs 3 --kwd-bin ./bin/kwd --outdir /tmp/kwd-agent-model-eval
```

Run a one-pair corpus pilot across all five synthetic task shapes with `--runs 1 --tasks all`. A full 30-pair release evaluation uses six runs per task:

```bash
CODEX_MODEL=gpt-5.6-terra npm run bench:agent-model -- \
  --runs 6 --tasks all --kwd-bin ./bin/kwd --outdir /tmp/kwd-agent-model-release
```

Store one JSON object per run:

```json
{"task_id":"release-check","run_id":1,"variant":"kwd","success":true,"input_tokens":4200,"output_tokens":310,"cached_input_tokens":0,"retries":0,"duration_ms":2400}
```

Required fields are `task_id`, `run_id`, `variant`, `success`, `input_tokens`, `output_tokens`, `retries`, and `duration_ms`. Then run:

```bash
node scripts/bench/agent_usage_eval.mjs runs.jsonl baseline kwd --enforce
```

Token reduction is calculated only from matched pairs where both variants succeed. The report shows both total input tokens and `input_tokens - cached_input_tokens`. The latter is diagnostic only: it is not a portable cost estimate because cached-token pricing depends on the model runtime. Success-rate changes still include every matched pair.

When one variant fails, `diagnostic_*_all_pair_*` fields still show token differences for investigation, but they do not satisfy the public token-reduction gate. Use `tokens_per_successful_task` and success rate alongside those diagnostics.

The baseline uses full-page reads before and after the actions. The candidate uses one targeted extraction and treats an exact strict post-click wait as the model-visible verification; the runner independently checks the result element after every variant. Both sequences use the same single model-visible Node evaluation command, which invokes each `kwd` command with direct process arguments and stops on the first failure. This avoids shell-quoting variance, giving either variant a static XPath advantage, requiring dynamic ref selection only on one side, or letting model round trips dominate the payload comparison.

## Acceptance gate

Use the following release gate before making a public token-efficiency claim:

- at least 30 paired runs across at least 5 task shapes;
- candidate success rate no more than 2 percentage points below baseline;
- median total-token reduction of at least 5% on successful pairs, counting cached input tokens;
- positive p10 token reduction, so savings are not limited to a few large pages;
- candidate retry p95 no worse than baseline;
- publish the model version, date, task corpus, prompts, and raw JSONL with the result.

The total-token gate is lower than the payload gate because Codex CLI reports a large fixed system/context allocation (including cached input) on every independent invocation. `kwd` cannot reduce that allocation. The gate therefore requires an observed whole-run saving that is consistent across tasks, while the deterministic payload benchmark separately guards the much larger browser-data reduction.

## 2026-07-18 result

The `five-shape-label-first-v4` protocol passed the release gate with `gpt-5.6-terra` at low reasoning effort:

- 30 paired runs across five local task shapes; 30/30 successful for both variants;
- median whole-run token reduction: 6.73%; p10: 6.55%;
- no success-rate delta and no retry p95 regression;
- baseline total tokens: 1,018,974; KWD total tokens: 951,035.

The complete per-run usage record is [2026-07-18-codex-terra-v4.jsonl](benchmarks/2026-07-18-codex-terra-v4.jsonl).

The result supports a measured end-to-end token-reduction claim for this Codex CLI protocol. It does not claim the same percentage for every model runtime or page shape.

## Cost calculation

Use the actual model or Codex credit rate in effect for the measurement date. Input, cached input, and output have separate rates, so total-token reduction is not a cost estimate by itself. The cost evaluator keeps those rates and their unit explicit:

```bash
node scripts/bench/agent_cost_eval.mjs docs/benchmarks/2026-07-18-codex-terra-v4.jsonl \
  --input-per-million INPUT_USD \
  --cached-input-per-million CACHED_INPUT_USD \
  --output-per-million OUTPUT_USD
```

It reports total cost for each variant and the savings calculated from matched successful pairs. The resulting unit is the same unit as the supplied rates, such as USD or Codex credits. Treat the supplied rates as part of the evidence record: Codex plan credits and API rates can change, and the CLI usage fields do not identify a portable dollar rate on their own.

### 2026-07-18 Codex credit result

Using the published `gpt-5.6-terra` rates of 62.5 input credits, 6.25 cached-input credits, and 375 output credits per million tokens, the existing 30 successful pairs cost:

- baseline: `16.544675` credits;
- KWD: `14.487388` credits;
- savings: `2.057288` credits (`12.43%`).

The rate snapshot is from OpenAI's [Codex rate card](https://help.openai.com/en/articles/20001106-codex-rate-card) on 2026-07-18. It measures the documented KWD CLI evaluation protocol, not the still-pending interactive MCP evaluation.

### 2026-07-18 interactive MCP pilot

The interactive Codex MCP path completed one read-only task with `gpt-5.6-terra` at low reasoning effort. It opened the local retention-policy fixture and returned `45 days` and `Trust Team` through `new_tab` and `read_summary`.

- input: `226,233` tokens (`205,568` cached);
- output: `758` tokens;
- estimated consumption at the same Terra rate: `2.860613` credits;
- one initial `goto` call was cancelled by the CLI, then the model recovered with `new_tab`.

The raw record is [2026-07-18-codex-mcp-terra-read.jsonl](benchmarks/2026-07-18-codex-mcp-terra-read.jsonl). This confirms the native MCP path and its per-task credit consumption, but it is a single candidate-only pilot and does not establish an MCP-specific savings rate.

Public claims must keep the scope attached to the result: the documented Codex CLI protocol measured both whole-run token reduction and model-credit savings, while the interactive MCP path has only a candidate-side pilot and no paired savings result yet.
