#!/usr/bin/env node

import { spawnSync } from "node:child_process";
import process from "node:process";

import { fixtureOrigin, taskDefinitions } from "./codex_agent_ab_eval.mjs";

function option(name) {
  const index = process.argv.indexOf(name);
  return index >= 0 ? process.argv[index + 1] : null;
}

const variant = option("--variant");
const taskID = option("--task");
const kwdBin = option("--kwd-bin");
const task = taskDefinitions.find((candidate) => candidate.id === taskID);
if (!task || !kwdBin || !["baseline", "kwd"].includes(variant)) {
  throw new Error("usage: run_agent_sequence.mjs --variant baseline|kwd --task <task-id> --kwd-bin <path>");
}

const calls = [["goto", `${fixtureOrigin}${task.path}`, "--wait", "load"]];
if (variant === "baseline") calls.push(["read"]);
else calls.push(["extract", "--xpath", task.contextXPath, "--max-chars", "300", "--max-nodes", "1", "--trim-whitespace"]);
for (const action of task.actions) {
  if (action.kind === "type") calls.push(["type", "--label", action.label, "--text", action.text]);
  if (action.kind === "click") calls.push(["click", "--label", action.label, "--wait-after", `text-change:${task.verification}`, "--wait-timeout", "5s", "--strict-wait"]);
}
if (variant === "baseline" && task.actions.length > 0) calls.push(["read"]);

for (const args of calls) {
  const result = spawnSync(kwdBin, args, { encoding: "utf8", env: process.env });
  process.stdout.write(result.stdout);
  process.stderr.write(result.stderr);
  if (result.status !== 0) process.exit(result.status ?? 1);
}
