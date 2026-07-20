import assert from "node:assert/strict";
import test from "node:test";

import { batchedCommandFor, commandsFor, parseCodexEvents, parseFinalMessage, shuffledVariants, taskDefinitions } from "./codex_agent_ab_eval.mjs";

test("parses Codex usage, failed commands, and final response", () => {
  const parsed = parseCodexEvents([
    '{"type":"item.completed","item":{"type":"command_execution","status":"failed"}}',
    '{"type":"item.completed","item":{"type":"agent_message","text":"{\\"status\\":\\"success\\"}"}}',
    '{"type":"turn.completed","usage":{"input_tokens":20,"cached_input_tokens":10,"output_tokens":3}}',
  ].join("\n"));
  assert.deepEqual(parsed.usage, { input_tokens: 20, cached_input_tokens: 10, output_tokens: 3 });
  assert.equal(parsed.retries, 1);
  assert.equal(parsed.finalMessage, '{"status":"success"}');
});

test("uses reproducible two-variant ordering", () => {
  assert.deepEqual(shuffledVariants(7, 1), shuffledVariants(7, 1));
  assert.deepEqual([...shuffledVariants(7, 1)].sort(), ["baseline", "kwd"]);
});

test("uses label-first commands without dynamic ref round trips", () => {
  const baseline = commandsFor("baseline", "/tmp/kwd");
  const candidate = commandsFor("kwd", "/tmp/kwd");
  assert.equal(baseline.length, 5);
  assert.equal(candidate.length, 4);
  assert.match(baseline.join("\n"), /type --label "Verification code"/);
  assert.match(candidate.join("\n"), /click --label "Verify release"/);
  assert.doesNotMatch(candidate.join("\n"), /--refs|--ref |read --summary/);
  const batch = batchedCommandFor("kwd", "/tmp/kwd");
  assert.match(batch, /run_agent_sequence\.mjs --variant kwd --task release-check/);
  assert.doesNotMatch(batch, /zsh| && /);
});

test("defines five task shapes with task-specific evidence and verification", () => {
  assert.equal(taskDefinitions.length, 5);
  assert.equal(new Set(taskDefinitions.map((task) => task.id)).size, 5);
  for (const task of taskDefinitions) {
    assert.ok(task.evidence);
    assert.ok(task.verification);
    assert.match(commandsFor("baseline", "/tmp/kwd", task.id)[0], new RegExp(task.path));
    assert.match(commandsFor("kwd", "/tmp/kwd", task.id)[1], /extract --xpath/);
  }
  assert.equal(commandsFor("baseline", "/tmp/kwd", "retention-policy").length, 2);
  assert.equal(commandsFor("kwd", "/tmp/kwd", "retention-policy").length, 2);
});

test("requires machine-readable final verification", () => {
  assert.deepEqual(parseFinalMessage('{"status":"success","evidence":"READY-42","verification":"Verification complete: ALPHA-7"}'), {
    status: "success",
    evidence: "READY-42",
    verification: "Verification complete: ALPHA-7",
  });
  assert.equal(parseFinalMessage("success"), null);
});
