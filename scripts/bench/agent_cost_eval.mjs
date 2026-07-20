#!/usr/bin/env node

import fs from "node:fs";
import { pathToFileURL } from "node:url";

function positiveNumber(value, name) {
  const number = Number(value);
  if (!Number.isFinite(number) || number < 0) throw new Error(`${name} must be a non-negative number`);
  return number;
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

export function costForRecord(record, rates) {
  const input = positiveNumber(record.input_tokens, "input_tokens");
  const cached = positiveNumber(record.cached_input_tokens ?? 0, "cached_input_tokens");
  const output = positiveNumber(record.output_tokens, "output_tokens");
  if (cached > input) throw new Error("cached_input_tokens must not exceed input_tokens");
  return ((input - cached) * rates.input + cached * rates.cachedInput + output * rates.output) / 1_000_000;
}

function summarize(records, rates) {
  const successes = records.filter((record) => record.success).length;
  const totalCost = records.reduce((sum, record) => sum + costForRecord(record, rates), 0);
  return {
    runs: records.length,
    successes,
    total_cost: totalCost,
    cost_per_successful_task: successes === 0 ? null : totalCost / successes,
  };
}

export function summarizeCosts(records, rates, baselineName = "baseline", candidateName = "kwd") {
  const variants = Object.fromEntries([...new Set(records.map((record) => record.variant))].sort().map((variant) => [
    variant,
    summarize(records.filter((record) => record.variant === variant), rates),
  ]));
  const pairs = new Map();
  for (const record of records) {
    const key = `${record.task_id}\u0000${record.run_id}`;
    if (!pairs.has(key)) pairs.set(key, new Map());
    pairs.get(key).set(record.variant, record);
  }
  const successfulPairs = [...pairs.values()].filter((pair) => {
    const baseline = pair.get(baselineName);
    const candidate = pair.get(candidateName);
    return baseline?.success && candidate?.success;
  });
  const baselineCost = successfulPairs.reduce((sum, pair) => sum + costForRecord(pair.get(baselineName), rates), 0);
  const candidateCost = successfulPairs.reduce((sum, pair) => sum + costForRecord(pair.get(candidateName), rates), 0);
  return {
    rates_per_million_tokens: rates,
    variants,
    comparison: {
      baseline: baselineName,
      candidate: candidateName,
      successful_pairs: successfulPairs.length,
      baseline_cost: baselineCost,
      candidate_cost: candidateCost,
      savings: baselineCost - candidateCost,
      cost_reduction_pct: baselineCost === 0 ? null : ((baselineCost - candidateCost) * 100) / baselineCost,
    },
  };
}

function parseArgs(argv) {
  const options = { baseline: "baseline", candidate: "kwd", rates: {} };
  const [file, ...rest] = argv;
  if (!file) throw new Error("usage: node scripts/bench/agent_cost_eval.mjs runs.jsonl --input-per-million N --cached-input-per-million N --output-per-million N");
  for (let index = 0; index < rest.length; index += 1) {
    const value = rest[index];
    if (value === "--input-per-million") options.rates.input = positiveNumber(rest[++index], value);
    else if (value === "--cached-input-per-million") options.rates.cachedInput = positiveNumber(rest[++index], value);
    else if (value === "--output-per-million") options.rates.output = positiveNumber(rest[++index], value);
    else if (value === "--baseline") options.baseline = rest[++index];
    else if (value === "--candidate") options.candidate = rest[++index];
    else throw new Error(`unknown option: ${value}`);
  }
  for (const name of ["input", "cachedInput", "output"]) {
    if (!(name in options.rates)) throw new Error(`missing rate: ${name}`);
  }
  return { file, ...options };
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  try {
    const options = parseArgs(process.argv.slice(2));
    console.log(JSON.stringify(summarizeCosts(readJSONL(options.file), options.rates, options.baseline, options.candidate), null, 2));
  } catch (error) {
    console.error(error.message);
    process.exitCode = 1;
  }
}
