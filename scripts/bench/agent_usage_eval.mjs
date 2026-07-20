#!/usr/bin/env node

import fs from "node:fs";
import { pathToFileURL } from "node:url";

function percentile(values, fraction) {
  if (values.length === 0) return null;
  const sorted = [...values].sort((a, b) => a - b);
  return sorted[Math.floor((sorted.length - 1) * fraction)];
}

function assertRecord(record, lineNumber) {
  for (const key of ["task_id", "run_id", "variant", "success", "input_tokens", "output_tokens", "retries", "duration_ms"]) {
    if (!(key in record)) throw new Error(`line ${lineNumber}: missing ${key}`);
  }
  if (typeof record.task_id !== "string" || record.task_id.trim() === "") {
    throw new Error(`line ${lineNumber}: task_id must be a non-empty string`);
  }
  if (typeof record.variant !== "string" || record.variant.trim() === "") {
    throw new Error(`line ${lineNumber}: variant must be a non-empty string`);
  }
  if (typeof record.success !== "boolean") {
    throw new Error(`line ${lineNumber}: success must be a boolean`);
  }
  for (const key of ["input_tokens", "output_tokens", "retries", "duration_ms"]) {
    if (!Number.isFinite(record[key]) || record[key] < 0) {
      throw new Error(`line ${lineNumber}: ${key} must be a non-negative number`);
    }
  }
  if ("cached_input_tokens" in record && (!Number.isFinite(record.cached_input_tokens) || record.cached_input_tokens < 0 || record.cached_input_tokens > record.input_tokens)) {
    throw new Error(`line ${lineNumber}: cached_input_tokens must be between zero and input_tokens`);
  }
}

function summarizeVariant(records) {
  const successes = records.filter((record) => record.success).length;
  const inputTokens = records.reduce((sum, record) => sum + record.input_tokens, 0);
  const cachedInputTokens = records.reduce((sum, record) => sum + (record.cached_input_tokens ?? 0), 0);
  const outputTokens = records.reduce((sum, record) => sum + record.output_tokens, 0);
  const totalTokens = records.reduce((sum, record) => sum + record.input_tokens + record.output_tokens, 0);
  return {
    runs: records.length,
    successes,
    success_rate: records.length === 0 ? null : successes / records.length,
    input_tokens: inputTokens,
    cached_input_tokens: cachedInputTokens,
    uncached_input_tokens: inputTokens - cachedInputTokens,
    output_tokens: outputTokens,
    total_tokens: totalTokens,
    uncached_total_tokens: inputTokens - cachedInputTokens + outputTokens,
    tokens_per_successful_task: successes === 0 ? null : totalTokens / successes,
    retries_p50: percentile(records.map((record) => record.retries), 0.5),
    retries_p95: percentile(records.map((record) => record.retries), 0.95),
    duration_ms_p50: percentile(records.map((record) => record.duration_ms), 0.5),
    duration_ms_p95: percentile(records.map((record) => record.duration_ms), 0.95),
  };
}

export function summarizeRecords(records, baselineName = "baseline", candidateName = "kwd") {
  records.forEach((record, index) => assertRecord(record, index + 1));
  const variants = Object.fromEntries(
    [...new Set(records.map((record) => record.variant))].sort().map((variant) => [
      variant,
      summarizeVariant(records.filter((record) => record.variant === variant)),
    ]),
  );

  const byPair = new Map();
  for (const record of records) {
    const key = `${record.task_id}\u0000${record.run_id}`;
    if (!byPair.has(key)) byPair.set(key, new Map());
    if (byPair.get(key).has(record.variant)) {
      throw new Error(`duplicate record for task_id=${record.task_id}, run_id=${record.run_id}, variant=${record.variant}`);
    }
    byPair.get(key).set(record.variant, record);
  }

  const pairs = [...byPair.values()].filter((pair) => pair.has(baselineName) && pair.has(candidateName));
  const successfulPairs = pairs.filter((pair) => pair.get(baselineName).success && pair.get(candidateName).success);
  const tokenReduction = (pair, uncached) => {
    const baseline = pair.get(baselineName);
    const candidate = pair.get(candidateName);
    const baselineTokens = baseline.input_tokens - (uncached ? (baseline.cached_input_tokens ?? 0) : 0) + baseline.output_tokens;
    const candidateTokens = candidate.input_tokens - (uncached ? (candidate.cached_input_tokens ?? 0) : 0) + candidate.output_tokens;
    if (baselineTokens === 0) {
      const label = uncached ? "baseline uncached token total" : "baseline token total";
      throw new Error(`${label} must be greater than zero for task_id=${baseline.task_id}, run_id=${baseline.run_id}`);
    }
    return ((baselineTokens - candidateTokens) * 100) / baselineTokens;
  };
  const reductions = successfulPairs.map((pair) => tokenReduction(pair, false));
  const uncachedReductions = successfulPairs.map((pair) => tokenReduction(pair, true));
  const allPairReductions = pairs.map((pair) => tokenReduction(pair, false));
  const allPairUncachedReductions = pairs.map((pair) => tokenReduction(pair, true));

  const baselineSuccessRate = pairs.length === 0 ? null : pairs.filter((pair) => pair.get(baselineName).success).length / pairs.length;
  const candidateSuccessRate = pairs.length === 0 ? null : pairs.filter((pair) => pair.get(candidateName).success).length / pairs.length;
  const medianReduction = percentile(reductions, 0.5);
  const p10Reduction = percentile(reductions, 0.1);
  const successDelta = baselineSuccessRate === null ? null : (candidateSuccessRate - baselineSuccessRate) * 100;
  const taskShapes = new Set(pairs.map((pair) => pair.get(baselineName).task_id)).size;
  const baselineRetryP95 = percentile(pairs.map((pair) => pair.get(baselineName).retries), 0.95);
  const candidateRetryP95 = percentile(pairs.map((pair) => pair.get(candidateName).retries), 0.95);
  const gateChecks = {
    paired_runs_at_least_30: pairs.length >= 30,
    task_shapes_at_least_5: taskShapes >= 5,
    median_token_reduction_at_least_5_pct: Number.isFinite(medianReduction) && medianReduction >= 5,
    p10_token_reduction_positive: Number.isFinite(p10Reduction) && p10Reduction > 0,
    success_rate_drop_within_2_pp: Number.isFinite(successDelta) && successDelta >= -2,
    retry_p95_not_worse:
      Number.isFinite(baselineRetryP95) && Number.isFinite(candidateRetryP95) && candidateRetryP95 <= baselineRetryP95,
  };

  return {
    variants,
    comparison: {
      baseline: baselineName,
      candidate: candidateName,
      paired_runs: pairs.length,
      paired_successes: successfulPairs.length,
      task_shapes: taskShapes,
      median_token_reduction_pct: medianReduction,
      p10_token_reduction_pct: p10Reduction,
      median_uncached_token_reduction_pct: percentile(uncachedReductions, 0.5),
      p10_uncached_token_reduction_pct: percentile(uncachedReductions, 0.1),
      diagnostic_median_all_pair_token_reduction_pct: percentile(allPairReductions, 0.5),
      diagnostic_p10_all_pair_token_reduction_pct: percentile(allPairReductions, 0.1),
      diagnostic_median_all_pair_uncached_token_reduction_pct: percentile(allPairUncachedReductions, 0.5),
      candidate_success_rate_delta_pp: successDelta,
    },
    acceptance_gate: {
      checks: gateChecks,
      passes: Object.values(gateChecks).every(Boolean),
    },
  };
}

function readJSONL(file) {
  return fs.readFileSync(file, "utf8").split(/\r?\n/).filter(Boolean).map((line, index) => {
    try {
      return JSON.parse(line);
    } catch (error) {
      throw new Error(`line ${index + 1}: ${error.message}`);
    }
  });
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  const file = process.argv[2];
  if (!file) {
    console.error("usage: node scripts/bench/agent_usage_eval.mjs runs.jsonl [baseline] [candidate] [--enforce]");
    process.exit(1);
  }
  const summary = summarizeRecords(readJSONL(file), process.argv[3], process.argv[4]);
  console.log(JSON.stringify(summary, null, 2));
  if (process.argv.includes("--enforce") && !summary.acceptance_gate.passes) {
    process.exitCode = 2;
  }
}
