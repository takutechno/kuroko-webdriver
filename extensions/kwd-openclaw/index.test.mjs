import assert from "node:assert/strict";
import test from "node:test";

import register from "./index.mjs";

async function registeredToolNames(pluginConfig = {}) {
  const tools = [];
  await register({
    pluginConfig: {
      bridgeBin: "/definitely-missing/kwd-openclaw",
      kwdBin: "/definitely-missing/kwd",
      ...pluginConfig,
    },
    logger: {
      info() {},
      warn() {},
    },
    registerTool(tool) {
      tools.push(tool.name);
    },
  });
  return tools;
}

test("action tools are hidden by default", async () => {
  const tools = await registeredToolNames();
  assert.equal(tools.includes("click"), false);
  assert.equal(tools.includes("type"), false);
  assert.equal(tools.includes("goto"), true);
});

test("action tools require explicit opt-in", async () => {
  const tools = await registeredToolNames({ allowActions: true });
  assert.equal(tools.includes("click"), true);
  assert.equal(tools.includes("type"), true);
});
