import { spawn } from "node:child_process";
import fs from "node:fs/promises";
import os from "node:os";
import path from "node:path";
import { fileURLToPath } from "node:url";

const PLUGIN_ROOT = path.dirname(fileURLToPath(import.meta.url));
const REPO_ROOT = path.resolve(PLUGIN_ROOT, "../..");
const DEFAULT_BRIDGE_BIN = path.join(REPO_ROOT, "bin", "kwd-openclaw");
const DEFAULT_KWD_BIN = path.join(REPO_ROOT, "bin", "kwd");
const DEFAULT_CAPTURE_DIR = path.join(os.tmpdir(), "kwd-openclaw-captures");
const BRIDGE_BUFFER_MS = 15_000;
const MAX_OUTPUT_BYTES = 2 * 1024 * 1024;
const OPTIONAL_TOOL_NAMES = new Set(["click", "type"]);

const FALLBACK_TOOLS = [
  {
    name: "search",
    description: "Run a search query and navigate to the search result page.",
    category: "navigation",
    mutating: false,
    default_timeout_ms: 60_000,
    input_schema: {
      type: "object",
      required: ["query"],
      properties: {
        query: { type: "string" },
        engine: { type: "string", enum: ["google", "bing", "perplexity"] },
        news: { type: "boolean" },
        tab: { type: "integer", minimum: 0 },
        tab_fallback: { type: "string", enum: ["", "first"] },
      },
      additionalProperties: false,
    },
  },
  {
    name: "ensure_tab",
    description: "Ensure a tab exists and optionally create a new tab if missing.",
    category: "navigation",
    mutating: false,
    default_timeout_ms: 15_000,
    input_schema: {
      type: "object",
      properties: {
        tab: { type: "integer", minimum: 0 },
        create_if_missing: { type: "boolean" },
        url: { type: "string" },
      },
      additionalProperties: false,
    },
  },
  {
    name: "new_tab",
    description: "Create a new tab and return its index and id.",
    category: "navigation",
    mutating: false,
    default_timeout_ms: 15_000,
    input_schema: {
      type: "object",
      properties: {
        url: { type: "string" },
      },
      additionalProperties: false,
    },
  },
  {
    name: "reset_to_blank",
    description: "Reset the selected tab to about:blank.",
    category: "navigation",
    mutating: false,
    default_timeout_ms: 30_000,
    input_schema: {
      type: "object",
      properties: {
        tab: { type: "integer", minimum: 0 },
        tab_fallback: { type: "string", enum: ["", "first"] },
      },
      additionalProperties: false,
    },
  },
  {
    name: "search_results",
    description: "Extract structured search results from the current page.",
    category: "read",
    mutating: false,
    default_timeout_ms: 30_000,
    input_schema: {
      type: "object",
      properties: {
        max_results: { type: "integer", minimum: 1 },
        include_domains: { type: "array", items: { type: "string" } },
        exclude_domains: { type: "array", items: { type: "string" } },
        prefer_domains: { type: "array", items: { type: "string" } },
        exclude_patterns: { type: "array", items: { type: "string" } },
        tab: { type: "integer", minimum: 0 },
        tab_fallback: { type: "string", enum: ["", "first"] },
      },
      additionalProperties: false,
    },
  },
  {
    name: "goto",
    description: "Navigate to an absolute URL.",
    category: "navigation",
    mutating: false,
    default_timeout_ms: 60_000,
    input_schema: {
      type: "object",
      required: ["url"],
      properties: {
        url: { type: "string" },
        wait: { type: "string", enum: ["", "load", "networkidle"] },
        tab: { type: "integer", minimum: 0 },
        tab_fallback: { type: "string", enum: ["", "first"] },
      },
      additionalProperties: false,
    },
  },
  {
    name: "read_summary",
    description: "Return the lightweight page summary for the active tab.",
    category: "read",
    mutating: false,
    default_timeout_ms: 30_000,
    input_schema: {
      type: "object",
      properties: {
        tab: { type: "integer", minimum: 0 },
        tab_fallback: { type: "string", enum: ["", "first"] },
      },
      additionalProperties: false,
    },
  },
  {
    name: "read_xpath",
    description: "Return a DOM summary with optional low-cost filters and refs.",
    category: "read",
    mutating: false,
    default_timeout_ms: 30_000,
    input_schema: {
      type: "object",
      properties: {
        xpath: { type: "string" },
        interactive_only: { type: "boolean" },
        compact: { type: "boolean" },
        max_depth: { type: "integer", minimum: 1 },
        refs: { type: "boolean" },
        tab: { type: "integer", minimum: 0 },
        tab_fallback: { type: "string", enum: ["", "first"] },
      },
      additionalProperties: false,
    },
  },
  {
    name: "extract_xpath",
    description: "Extract low-cost text from the specified XPath or ref.",
    category: "read",
    mutating: false,
    default_timeout_ms: 30_000,
    input_schema: {
      type: "object",
      properties: {
        xpath: { type: "string" },
        ref: { type: "string" },
        max_chars: { type: "integer", minimum: 1 },
        max_nodes: { type: "integer", minimum: 1 },
        trim_whitespace: { type: "boolean" },
        dedupe: { type: "boolean" },
        tab: { type: "integer", minimum: 0 },
        tab_fallback: { type: "string", enum: ["", "first"] },
      },
      additionalProperties: false,
    },
  },
  {
    name: "capture_xpath",
    description: "Capture the specified XPath or ref to a PNG file.",
    category: "capture",
    mutating: false,
    default_timeout_ms: 30_000,
    input_schema: {
      type: "object",
      properties: {
        xpath: { type: "string" },
        ref: { type: "string" },
        fit_content: { type: "boolean" },
        padding: { type: "integer", minimum: 0 },
        min_width: { type: "integer", minimum: 1 },
        min_height: { type: "integer", minimum: 1 },
        dpr: { type: "number", minimum: 1, maximum: 3 },
        max_bytes: { type: "integer", minimum: 1 },
        task_id: { type: "string" },
        max_captures: { type: "integer", minimum: 1 },
        tab: { type: "integer", minimum: 0 },
        tab_fallback: { type: "string", enum: ["", "first"] },
      },
      additionalProperties: false,
    },
  },
  {
    name: "click",
    description: "Click an element resolved by XPath, label, or ref.",
    category: "action",
    mutating: true,
    default_timeout_ms: 30_000,
    input_schema: {
      type: "object",
      properties: {
        xpath: { type: "string" },
        label: { type: "string" },
        ref: { type: "string" },
        label_contains: { type: "boolean" },
        first_match: { type: "boolean" },
        wait: { type: "string", enum: ["", "visible"] },
        wait_after: { type: "string" },
        wait_timeout_ms: { type: "integer", minimum: 1 },
        wait_poll_ms: { type: "integer", minimum: 1 },
        strict_wait: { type: "boolean" },
        tab: { type: "integer", minimum: 0 },
        tab_fallback: { type: "string", enum: ["", "first"] },
      },
      additionalProperties: false,
    },
  },
  {
    name: "type",
    description: "Type text into an element resolved by XPath, label, or ref.",
    category: "action",
    mutating: true,
    default_timeout_ms: 30_000,
    input_schema: {
      type: "object",
      required: ["text"],
      properties: {
        xpath: { type: "string" },
        label: { type: "string" },
        ref: { type: "string" },
        label_contains: { type: "boolean" },
        first_match: { type: "boolean" },
        text: { type: "string" },
        tab: { type: "integer", minimum: 0 },
        tab_fallback: { type: "string", enum: ["", "first"] },
      },
      additionalProperties: false,
    },
  },
];

function normalizeString(value) {
  return typeof value === "string" ? value.trim() : "";
}

function normalizeStringList(value) {
  if (!Array.isArray(value)) {
    return [];
  }
  return value.map((entry) => normalizeString(entry)).filter(Boolean);
}

function resolvePluginConfig(api) {
  const cfg = api?.pluginConfig && typeof api.pluginConfig === "object" ? api.pluginConfig : {};
  return {
    bridgeBin: resolvePathValue(cfg.bridgeBin, DEFAULT_BRIDGE_BIN),
    kwdBin: resolvePathValue(cfg.kwdBin, DEFAULT_KWD_BIN),
    allowActions: typeof cfg.allowActions === "boolean" ? cfg.allowActions : false,
    allowedTools: normalizeStringList(cfg.allowedTools),
    deniedTools: normalizeStringList(cfg.deniedTools),
    captureDir: resolvePathValue(cfg.captureDir, DEFAULT_CAPTURE_DIR),
  };
}

function resolvePathValue(value, fallback) {
  const raw = normalizeString(value) || fallback;
  if (!raw) {
    return raw;
  }
  if (raw.startsWith("~")) {
    return path.resolve(raw.replace(/^~(?=$|[\\/])/, os.homedir()));
  }
  if (path.isAbsolute(raw)) {
    return raw;
  }
  return path.resolve(REPO_ROOT, raw);
}

function shouldExposeTool(tool, cfg) {
  if (cfg.allowedTools.length > 0 && !cfg.allowedTools.includes(tool.name)) {
    return false;
  }
  if (cfg.deniedTools.includes(tool.name)) {
    return false;
  }
  if (tool.mutating && !cfg.allowActions) {
    return false;
  }
  return true;
}

function buildBridgeEnv(cfg) {
  const env = { ...process.env };
  env.KWD_BIN = cfg.kwdBin;
  env.KWD_OPENCLAW_ALLOW_ACTIONS = cfg.allowActions ? "true" : "false";
  env.KWD_OPENCLAW_CAPTURE_DIR = cfg.captureDir;
  env.KWD_OPENCLAW_EXPOSE_CAPTURE_PATH = "true";
  if (cfg.allowedTools.length > 0) {
    env.KWD_OPENCLAW_ALLOWED_TOOLS = cfg.allowedTools.join(",");
  } else {
    delete env.KWD_OPENCLAW_ALLOWED_TOOLS;
  }
  if (cfg.deniedTools.length > 0) {
    env.KWD_OPENCLAW_DENIED_TOOLS = cfg.deniedTools.join(",");
  } else {
    delete env.KWD_OPENCLAW_DENIED_TOOLS;
  }
  return env;
}

async function runBridge({ bin, args, input, env, timeoutMs }) {
  return await new Promise((resolve, reject) => {
    const child = spawn(bin, args, {
      env,
      stdio: ["pipe", "pipe", "pipe"],
    });

    let stdout = "";
    let stderr = "";
    let stdoutBytes = 0;
    let stderrBytes = 0;
    let timedOut = false;

    const timer = setTimeout(() => {
      timedOut = true;
      child.kill("SIGTERM");
      setTimeout(() => child.kill("SIGKILL"), 1_000).unref();
    }, timeoutMs);

    const onData = (chunk, sink) => {
      const bytes = Buffer.byteLength(chunk);
      sink.append(chunk, bytes);
      if (stdoutBytes + stderrBytes > MAX_OUTPUT_BYTES) {
        child.kill("SIGTERM");
      }
    };

    child.stdout.setEncoding("utf8");
    child.stderr.setEncoding("utf8");
    child.stdout.on("data", (chunk) => {
      onData(chunk, {
        append(value, bytes) {
          stdout += value;
          stdoutBytes += bytes;
        },
      });
    });
    child.stderr.on("data", (chunk) => {
      onData(chunk, {
        append(value, bytes) {
          stderr += value;
          stderrBytes += bytes;
        },
      });
    });
    child.on("error", (error) => {
      clearTimeout(timer);
      reject(error);
    });
    child.on("close", (code, signal) => {
      clearTimeout(timer);
      resolve({
        code: code ?? (signal ? 1 : 0),
        signal,
        stdout: stdout.trim(),
        stderr: stderr.trim(),
        timedOut,
      });
    });

    if (input === undefined) {
      child.stdin.end();
      return;
    }
    child.stdin.end(JSON.stringify(input));
  });
}

async function describeBridge(api, cfg) {
  const result = await runBridge({
    bin: cfg.bridgeBin,
    args: ["describe"],
    env: buildBridgeEnv(cfg),
    timeoutMs: 10_000,
  });
  if (result.timedOut) {
    throw new Error("kwd-openclaw describe timed out");
  }
  if (result.code !== 0) {
    throw new Error(result.stderr || result.stdout || "kwd-openclaw describe failed");
  }
  const parsed = JSON.parse(result.stdout || "{}");
  if (!Array.isArray(parsed.tools) || parsed.tools.length === 0) {
    throw new Error("kwd-openclaw describe returned no tools");
  }
  api.logger.info(
    `[kwd-openclaw] loaded ${parsed.tools.length} tool definitions from ${cfg.bridgeBin}`,
  );
  return parsed.tools;
}

function formatBridgeFailure(response) {
  const status = normalizeString(response?.status) || "error";
  const code = normalizeString(response?.error?.code);
  const message =
    normalizeString(response?.error?.message) ||
    normalizeString(response?.error?.details) ||
    `kwd-openclaw ${status}`;
  return `${code ? `${code}: ` : ""}${message}`;
}

async function maybeCaptureImage(response) {
  if (!response?.ok || response.tool !== "capture_xpath") {
    return null;
  }
  const outputPath = normalizeString(response?.data?.output_path);
  if (!outputPath) {
    return null;
  }
  const image = await fs.readFile(outputPath);
  return {
    type: "image",
    data: image.toString("base64"),
    mimeType: "image/png",
  };
}

function createTool(api, cfg, tool) {
  return {
    name: tool.name,
    description: tool.description,
    parameters: tool.input_schema || {
      type: "object",
      properties: {},
      additionalProperties: false,
    },
    async execute(_toolCallId, params) {
      const result = await runBridge({
        bin: cfg.bridgeBin,
        args: ["call"],
        input: {
          tool: tool.name,
          input: params && typeof params === "object" ? params : {},
        },
        env: buildBridgeEnv(cfg),
        timeoutMs: Math.max(10_000, Number(tool.default_timeout_ms || 30_000) + BRIDGE_BUFFER_MS),
      });
      if (result.timedOut) {
        throw new Error(`${tool.name} timed out waiting for kwd-openclaw`);
      }
      if (result.code !== 0) {
        throw new Error(result.stderr || result.stdout || `${tool.name} failed to invoke kwd-openclaw`);
      }

      let response;
      try {
        response = JSON.parse(result.stdout || "{}");
      } catch (error) {
        throw new Error(
          `${tool.name} returned invalid JSON from kwd-openclaw: ${error instanceof Error ? error.message : String(error)}`,
        );
      }
      if (!response?.ok) {
        throw new Error(formatBridgeFailure(response));
      }

      const image = await maybeCaptureImage(response);
      const modelResponse = JSON.parse(JSON.stringify(response));
      if (modelResponse?.data && typeof modelResponse.data === "object") {
        delete modelResponse.data.output_path;
      }
      const content = [
        {
          type: "text",
          text: JSON.stringify(modelResponse, null, 2),
        },
      ];
      if (image) {
        content.push(image);
      }
      return {
        content,
        details: modelResponse,
      };
    },
  };
}

export default async function register(api) {
  const cfg = resolvePluginConfig(api);
  let tools = FALLBACK_TOOLS;

  try {
    tools = await describeBridge(api, cfg);
  } catch (error) {
    const message = error instanceof Error ? error.message : String(error);
    api.logger.warn(
      `[kwd-openclaw] falling back to bundled tool definitions because bridge describe failed: ${message}`,
    );
  }

  const visibleTools = tools.filter((tool) => shouldExposeTool(tool, cfg));
  for (const tool of visibleTools) {
    api.registerTool(createTool(api, cfg, tool), {
      optional: OPTIONAL_TOOL_NAMES.has(tool.name),
    });
  }

  api.logger.info(
    `[kwd-openclaw] registered ${visibleTools.length} tools (actions ${cfg.allowActions ? "enabled" : "disabled"})`,
  );
}
