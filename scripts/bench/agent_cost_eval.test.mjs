import assert from "node:assert/strict";
import test from "node:test";

import { costForRecord, summarizeCosts } from "./agent_cost_eval.mjs";

const rates = { input: 2, cachedInput: 0.5, output: 8 };

test("prices uncached input, cached input, and output separately", () => {
  const cost = costForRecord({ input_tokens: 1_000_000, cached_input_tokens: 600_000, output_tokens: 100_000 }, rates);
  assert.equal(cost, 1.9);
});

test("compares costs only across matched successful pairs", () => {
  const report = summarizeCosts([
    { task_id: "task", run_id: 1, variant: "baseline", success: true, input_tokens: 1000, cached_input_tokens: 500, output_tokens: 100 },
    { task_id: "task", run_id: 1, variant: "kwd", success: true, input_tokens: 700, cached_input_tokens: 400, output_tokens: 80 },
    { task_id: "task", run_id: 2, variant: "baseline", success: true, input_tokens: 1000, cached_input_tokens: 500, output_tokens: 100 },
    { task_id: "task", run_id: 2, variant: "kwd", success: false, input_tokens: 100, cached_input_tokens: 50, output_tokens: 10 },
  ], rates);
  assert.equal(report.comparison.successful_pairs, 1);
  assert.ok(report.comparison.savings > 0);
  assert.ok(report.comparison.cost_reduction_pct > 0);
});
