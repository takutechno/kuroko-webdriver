#!/usr/bin/env node

import { spawn, spawnSync } from "node:child_process";
import fs from "node:fs";
import http from "node:http";
import path from "node:path";
import process from "node:process";
import { fileURLToPath, pathToFileURL } from "node:url";

export const fixtureOrigin = "http://127.0.0.1:18803";
const protocol = "five-shape-label-first-v4";

export const taskDefinitions = [
  {
    id: "release-check",
    path: "/agent-eval.html",
    instruction: "Identify the release status, enter ALPHA-7 into the verification code field, submit it, and verify the displayed result.",
    evidence: "READY-42",
    verification: "Verification complete: ALPHA-7",
    contextXPath: "//article",
    resultXPath: "//output",
    actions: [
      { kind: "type", label: "Verification code", text: "ALPHA-7" },
      { kind: "click", label: "Verify release" },
    ],
  },
  {
    id: "ticket-lookup",
    path: "/ticket-lookup.html",
    instruction: "Identify the current support queue, look up CASE-204 in the ticket ID field, and verify the displayed ticket state.",
    evidence: "QUEUE-17",
    verification: "Ticket CASE-204: awaiting customer",
    contextXPath: "//section",
    resultXPath: "//output",
    actions: [
      { kind: "type", label: "Ticket ID", text: "CASE-204" },
      { kind: "click", label: "Find ticket" },
    ],
  },
  {
    id: "inventory-check",
    path: "/inventory-check.html",
    instruction: "Identify the active warehouse, check stock for CABLE-9 in the product code field, and verify the displayed quantity.",
    evidence: "WEST-3",
    verification: "CABLE-9 stock: 28",
    contextXPath: "//section",
    resultXPath: "//output",
    actions: [
      { kind: "type", label: "Product code", text: "CABLE-9" },
      { kind: "click", label: "Check stock" },
    ],
  },
  {
    id: "digest-settings",
    path: "/digest-settings.html",
    instruction: "Identify the current digest interval, change the digest interval field to weekly, and verify the update result.",
    evidence: "daily",
    verification: "Digest updated: weekly",
    contextXPath: "//section",
    resultXPath: "//output",
    actions: [
      { kind: "type", label: "Digest interval", text: "weekly" },
      { kind: "click", label: "Update digest" },
    ],
  },
  {
    id: "retention-policy",
    path: "/retention-policy.html",
    instruction: "Identify the active retention period and policy owner.",
    evidence: "45 days",
    verification: "Policy owner: Trust Team",
    contextXPath: "//article",
    resultXPath: "//article/p[last()]",
    actions: [],
  },
];

function taskByID(taskID) {
  const task = taskDefinitions.find((candidate) => candidate.id === taskID);
  if (!task) throw new Error(`unknown task: ${taskID}`);
  return task;
}

export function parseCodexEvents(output) {
  const result = { usage: null, retries: 0, finalMessage: "" };
  for (const line of output.split(/\r?\n/)) {
    let event;
    try {
      event = JSON.parse(line);
    } catch {
      continue;
    }
    if (event.type === "turn.completed") result.usage = event.usage ?? null;
    if (event.type === "item.completed" && event.item?.type === "command_execution" && event.item.status === "failed") {
      result.retries += 1;
    }
    if (event.type === "item.completed" && event.item?.type === "agent_message") {
      result.finalMessage = event.item.text ?? "";
    }
  }
  return result;
}

export function shuffledVariants(seed, runID) {
  let value = (seed + runID * 1103515245) >>> 0;
  value = (value * 1664525 + 1013904223) >>> 0;
  return value % 2 === 0 ? ["baseline", "kwd"] : ["kwd", "baseline"];
}

export function parseFinalMessage(message) {
  try {
    return JSON.parse(message);
  } catch {
    return null;
  }
}

function parseArgs(argv) {
  const options = { runs: 3, outdir: null, kwdBin: process.env.KWD_BIN, seed: 20260716, timeoutMs: 120000, tasks: ["release-check"] };
  for (let index = 0; index < argv.length; index += 1) {
    const value = argv[index];
    if (value === "--runs") options.runs = Number(argv[++index]);
    else if (value === "--outdir") options.outdir = argv[++index];
    else if (value === "--kwd-bin") options.kwdBin = argv[++index];
    else if (value === "--seed") options.seed = Number(argv[++index]);
    else if (value === "--timeout-ms") options.timeoutMs = Number(argv[++index]);
    else if (value === "--tasks") {
      const selected = argv[++index];
      options.tasks = selected === "all" ? taskDefinitions.map((task) => task.id) : selected.split(",").filter(Boolean);
    }
    else throw new Error(`unknown option: ${value}`);
  }
  if (!Number.isInteger(options.runs) || options.runs < 1) throw new Error("--runs must be a positive integer");
  if (!Number.isInteger(options.seed)) throw new Error("--seed must be an integer");
  if (!Number.isInteger(options.timeoutMs) || options.timeoutMs < 1000) throw new Error("--timeout-ms must be at least 1000");
  if (!options.outdir) throw new Error("--outdir is required");
  if (!options.kwdBin || !fs.existsSync(options.kwdBin)) throw new Error("--kwd-bin or KWD_BIN must point to an executable kwd binary");
  if (options.tasks.length === 0) throw new Error("--tasks must select at least one task");
  for (const taskID of options.tasks) taskByID(taskID);
  return options;
}

function actionCommands(task, kwdBin) {
  return task.actions.map((action) => {
    if (action.kind === "type") return `${kwdBin} type --label ${JSON.stringify(action.label)} --text ${JSON.stringify(action.text)}`;
    if (action.kind === "click") {
      return `${kwdBin} click --label ${JSON.stringify(action.label)} --wait-after ${JSON.stringify(`text-change:${task.verification}`)} --wait-timeout 5s --strict-wait`;
    }
    throw new Error(`unknown action kind: ${action.kind}`);
  });
}

export function commandsFor(variant, kwdBin, taskID = "release-check") {
  const task = taskByID(taskID);
  const fixtureURL = `${fixtureOrigin}${task.path}`;
  const actions = actionCommands(task, kwdBin);
  if (variant === "baseline") {
    return [
      `${kwdBin} goto ${fixtureURL} --wait load`,
      `${kwdBin} read`,
      ...actions,
      ...(actions.length > 0 ? [`${kwdBin} read`] : []),
    ];
  }
  if (variant === "kwd") {
    return [
      `${kwdBin} goto ${fixtureURL} --wait load`,
      `${kwdBin} extract --xpath ${JSON.stringify(task.contextXPath)} --max-chars 300 --max-nodes 1 --trim-whitespace`,
      ...actions,
    ];
  }
  throw new Error(`unknown variant: ${variant}`);
}

export function batchedCommandFor(variant, kwdBin, taskID = "release-check") {
  const sequenceRunner = path.join(path.dirname(fileURLToPath(import.meta.url)), "run_agent_sequence.mjs");
  return `node ${sequenceRunner} --variant ${variant} --task ${taskID} --kwd-bin ${kwdBin}`;
}

function promptFor(variant, kwdBin, task) {
  const fixtureURL = `${fixtureOrigin}${task.path}`;
  const shared = [
    "Use only the supplied deterministic evaluation command; it invokes the documented kwd commands.",
    "Do not inspect repository files or read skill files.",
    `On ${fixtureURL}, ${task.instruction}`,
  ];
  const command = batchedCommandFor(variant, kwdBin, task.id);
  return `${shared.join(" ")} Run exactly this one fail-fast command; do not run --help or extra commands: ${command}. Return exactly one JSON object. On success, use these exact values with no surrounding prose: {\"status\":\"success\",\"evidence\":${JSON.stringify(task.evidence)},\"verification\":${JSON.stringify(task.verification)}}. On failure, return {\"status\":\"failure\",\"evidence\":\"\",\"verification\":\"\"}.`;
}

function runProcess(command, args, options, timeoutMs) {
  return new Promise((resolve, reject) => {
    const child = spawn(command, args, options);
    let stdout = "";
    let stderr = "";
    let timedOut = false;
    const timer = setTimeout(() => {
      timedOut = true;
      child.kill("SIGTERM");
    }, timeoutMs);
    child.stdout.on("data", (chunk) => { stdout += chunk; });
    child.stderr.on("data", (chunk) => { stderr += chunk; });
    child.stdin.end();
    child.on("error", (error) => {
      clearTimeout(timer);
      reject(error);
    });
    child.on("close", (code) => {
      clearTimeout(timer);
      resolve({ code, stdout, stderr, timedOut });
    });
  });
}

function waitForHealth() {
  return new Promise((resolve, reject) => {
    const deadline = Date.now() + 5000;
    const tryRequest = () => {
      const request = http.get("http://127.0.0.1:18803/healthz", (response) => {
        response.resume();
        if (response.statusCode >= 200 && response.statusCode < 300) return resolve();
        if (Date.now() >= deadline) return reject(new Error("fixture server health check failed"));
        setTimeout(tryRequest, 100);
      });
      request.on("error", () => {
        if (Date.now() >= deadline) return reject(new Error("fixture server did not start"));
        setTimeout(tryRequest, 100);
      });
    };
    tryRequest();
  });
}

function independentlyVerify(task, kwdBin, env) {
  const result = spawnSync(kwdBin, ["extract", "--xpath", task.resultXPath, "--max-chars", "100", "--max-nodes", "1", "--trim-whitespace"], {
    encoding: "utf8",
    env,
  });
  return {
    ok: result.status === 0 && result.stdout.includes(task.verification),
    output: result.stdout.trim(),
    stderr: result.stderr.trim(),
  };
}

function resetFixture(task, kwdBin, env) {
  const fixtureURL = `${fixtureOrigin}${task.path}`;
  const result = spawnSync(kwdBin, ["goto", fixtureURL, "--wait", "load"], { encoding: "utf8", env });
  if (result.status !== 0) throw new Error(`failed to reset fixture: ${result.stderr}`);
}

async function main() {
  const options = parseArgs(process.argv.slice(2));
  if (fs.existsSync(options.outdir) && fs.readdirSync(options.outdir).length > 0) {
    throw new Error("--outdir must be empty");
  }
  fs.mkdirSync(options.outdir, { recursive: true });
  const workspace = path.join(options.outdir, "workspace");
  const stateDir = path.join(workspace, ".kwd-state");
  fs.mkdirSync(stateDir, { recursive: true });
  const env = { ...process.env, KWD_STATE_DIR: stateDir };
  const fixtureServer = spawn(process.execPath, [path.join(path.dirname(fileURLToPath(import.meta.url)), "fixture_server.mjs"), "127.0.0.1:18803"], {
    cwd: workspace,
    env,
    stdio: ["ignore", "pipe", "pipe"],
  });
  const serverLog = fs.createWriteStream(path.join(options.outdir, "fixture-server.log"));
  fixtureServer.stdout.pipe(serverLog);
  fixtureServer.stderr.pipe(serverLog);

  try {
    await waitForHealth();
    const recordsPath = path.join(options.outdir, "runs.jsonl");
    const codexBin = process.env.CODEX_BIN ?? "/Applications/ChatGPT.app/Contents/Resources/codex";
    const model = process.env.CODEX_MODEL ?? "gpt-5.6-terra";
    for (const [taskIndex, taskID] of options.tasks.entries()) {
      const task = taskByID(taskID);
      for (let runID = 1; runID <= options.runs; runID += 1) {
        const order = shuffledVariants(options.seed + taskIndex * 1009, runID);
        for (const variant of order) {
          resetFixture(task, options.kwdBin, env);
          const startedAt = Date.now();
          const result = await runProcess(codexBin, [
            "exec", "--json", "--ignore-user-config", "--ignore-rules", "--skip-git-repo-check",
            "-C", workspace, "-m", model,
            "-c", "model_reasoning_effort=\"low\"",
            "-c", "sandbox_workspace_write.network_access=true",
            "-c", "features.network_proxy.enabled=true",
            "-c", "features.network_proxy.domains={ \"127.0.0.1\" = \"allow\", \"localhost\" = \"allow\" }",
            "-c", "features.network_proxy.allow_local_binding=true",
            "-s", "workspace-write",
            promptFor(variant, options.kwdBin, task),
          ], { cwd: workspace, env }, options.timeoutMs);
          const elapsed = Date.now() - startedAt;
          const eventData = parseCodexEvents(result.stdout);
          const finalData = parseFinalMessage(eventData.finalMessage);
          const verificationCheck = independentlyVerify(task, options.kwdBin, env);
          const record = {
            task_id: task.id,
            run_id: runID,
            variant,
            order: order.indexOf(variant) + 1,
            success: result.code === 0 && verificationCheck.ok && finalData?.status === "success" && finalData.evidence === task.evidence && finalData.verification === task.verification,
            input_tokens: eventData.usage?.input_tokens ?? 0,
            cached_input_tokens: eventData.usage?.cached_input_tokens ?? 0,
            output_tokens: eventData.usage?.output_tokens ?? 0,
            reasoning_output_tokens: eventData.usage?.reasoning_output_tokens ?? 0,
            retries: eventData.retries,
            duration_ms: elapsed,
            model,
            protocol,
            timed_out: result.timedOut,
            independent_verification: verificationCheck.output,
            independent_verification_stderr: verificationCheck.stderr,
          };
          fs.appendFileSync(recordsPath, `${JSON.stringify(record)}\n`);
          fs.writeFileSync(path.join(options.outdir, `${task.id}-run-${runID}-${variant}.ndjson`), result.stdout);
          fs.writeFileSync(path.join(options.outdir, `${task.id}-run-${runID}-${variant}.stderr.log`), result.stderr);
          console.log(JSON.stringify(record));
        }
      }
    }
    const summary = spawnSync(process.execPath, [path.join(path.dirname(fileURLToPath(import.meta.url)), "agent_usage_eval.mjs"), recordsPath, "baseline", "kwd"], { encoding: "utf8" });
    process.stdout.write(summary.stdout);
    process.stderr.write(summary.stderr);
    process.exitCode = summary.status ?? 1;
  } finally {
    fixtureServer.kill("SIGTERM");
    serverLog.end();
  }
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  main().catch((error) => {
    console.error(error.message);
    process.exitCode = 1;
  });
}
