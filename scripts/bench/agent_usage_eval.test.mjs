import assert from "node:assert/strict";
import test from "node:test";

import { summarizeRecords } from "./agent_usage_eval.mjs";

test("compares only matched successful pairs for token reduction", () => {
  const records = [
    { task_id: "a", run_id: 1, variant: "baseline", success: true, input_tokens: 900, output_tokens: 100, retries: 1, duration_ms: 2000 },
    { task_id: "a", run_id: 1, variant: "kwd", success: true, input_tokens: 400, output_tokens: 100, retries: 0, duration_ms: 1200 },
    { task_id: "b", run_id: 1, variant: "baseline", success: true, input_tokens: 700, output_tokens: 100, retries: 0, duration_ms: 1500 },
    { task_id: "b", run_id: 1, variant: "kwd", success: false, input_tokens: 200, output_tokens: 100, retries: 2, duration_ms: 3000 },
  ];

  const summary = summarizeRecords(records);
  assert.equal(summary.comparison.paired_runs, 2);
  assert.equal(summary.comparison.paired_successes, 1);
  assert.equal(summary.comparison.median_token_reduction_pct, 50);
  assert.equal(summary.comparison.candidate_success_rate_delta_pp, -50);
  assert.equal(summary.acceptance_gate.passes, false);
});

test("passes the release gate for a sufficiently broad successful evaluation", () => {
  const records = [];
  for (let run = 1; run <= 30; run += 1) {
    const taskId = `task-${run % 5}`;
    records.push({ task_id: taskId, run_id: run, variant: "baseline", success: true, input_tokens: 900, output_tokens: 100, retries: 1, duration_ms: 2000 });
    records.push({ task_id: taskId, run_id: run, variant: "kwd", success: true, input_tokens: 500, output_tokens: 100, retries: 0, duration_ms: 1200 });
  }

  const summary = summarizeRecords(records);
  assert.equal(summary.comparison.task_shapes, 5);
  assert.equal(summary.acceptance_gate.passes, true);
});

test("requires at least five percent whole-run token reduction", () => {
  const records = [];
  for (let run = 1; run <= 30; run += 1) {
    const taskId = `task-${run % 5}`;
    records.push({ task_id: taskId, run_id: run, variant: "baseline", success: true, input_tokens: 900, output_tokens: 100, retries: 0, duration_ms: 1000 });
    records.push({ task_id: taskId, run_id: run, variant: "kwd", success: true, input_tokens: 860, output_tokens: 100, retries: 0, duration_ms: 900 });
  }
  const summary = summarizeRecords(records);
  assert.equal(summary.acceptance_gate.checks.median_token_reduction_at_least_5_pct, false);
  assert.equal(summary.acceptance_gate.passes, false);
});

test("reports cached and uncached token reductions separately", () => {
  const records = [
    { task_id: "a", run_id: 1, variant: "baseline", success: true, input_tokens: 1000, cached_input_tokens: 800, output_tokens: 100, retries: 0, duration_ms: 1000 },
    { task_id: "a", run_id: 1, variant: "kwd", success: true, input_tokens: 900, cached_input_tokens: 600, output_tokens: 100, retries: 0, duration_ms: 1000 },
  ];
  const summary = summarizeRecords(records);
  assert.equal(summary.variants.baseline.uncached_total_tokens, 300);
  assert.equal(summary.variants.kwd.uncached_total_tokens, 400);
  assert.equal(summary.comparison.median_token_reduction_pct, 100 / 11);
  assert.equal(summary.comparison.median_uncached_token_reduction_pct, -100 / 3);
});

test("rejects duplicate records for the same pair and variant", () => {
  const record = { task_id: "a", run_id: 1, variant: "kwd", success: true, input_tokens: 10, output_tokens: 2, retries: 0, duration_ms: 20 };
  assert.throws(() => summarizeRecords([record, { ...record }]), /duplicate record/);
});

test("reports all-pair token diagnostics when only the candidate succeeds", () => {
  const records = [
    { task_id: "a", run_id: 1, variant: "baseline", success: false, input_tokens: 900, output_tokens: 100, retries: 0, duration_ms: 1000 },
    { task_id: "a", run_id: 1, variant: "kwd", success: true, input_tokens: 700, output_tokens: 100, retries: 0, duration_ms: 900 },
  ];
  const summary = summarizeRecords(records);
  assert.equal(summary.comparison.paired_successes, 0);
  assert.equal(summary.comparison.median_token_reduction_pct, null);
  assert.equal(summary.comparison.diagnostic_median_all_pair_token_reduction_pct, 20);
});
