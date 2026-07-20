#!/usr/bin/env node

import fs from "node:fs";
import http from "node:http";
import path from "node:path";
import { fileURLToPath } from "node:url";

const address = process.argv[2] ?? "127.0.0.1:18080";
const fixtureRoot = process.argv[3] ?? path.join(path.dirname(fileURLToPath(import.meta.url)), "fixtures");
const separator = address.lastIndexOf(":");
const host = address.slice(0, separator);
const port = Number(address.slice(separator + 1));

if (!host || !Number.isInteger(port)) {
  throw new Error(`invalid address: ${address}`);
}

const server = http.createServer((request, response) => {
  if (request.url === "/healthz") {
    response.writeHead(204).end();
    return;
  }

  const pathname = new URL(request.url, `http://${address}`).pathname;
  const fixtureName = pathname === "/" ? "agent-eval.html" : pathname.slice(1);
  if (!/^[a-z0-9-]+\.html$/.test(fixtureName)) {
    response.writeHead(404).end("not found");
    return;
  }

  const fixturePath = path.join(fixtureRoot, fixtureName);
  if (!fs.existsSync(fixturePath)) {
    response.writeHead(404).end("not found");
    return;
  }
  const fixture = fs.readFileSync(fixturePath);
  response.writeHead(200, { "content-type": "text/html; charset=utf-8" }).end(fixture);
});

server.listen(port, host, () => {
  console.log(`serving benchmark fixture at http://${address}`);
});
