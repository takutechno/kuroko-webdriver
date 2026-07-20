#!/usr/bin/env bash
set -euo pipefail

QUERY=${1:-"OpenClaw 最新 ニュース"}
OUTDIR=${2:-"/tmp/kwd-bench"}
RUNID=${3:-1}
IMAGE=${4:-"mcr.microsoft.com/playwright:v1.42.1-jammy"}
PLAYWRIGHT_VERSION=${5:-"1.42.1"}

mkdir -p "$OUTDIR"

SCRIPT_DIR=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
REPO_ROOT=$(cd "${SCRIPT_DIR}/../.." && pwd)
NPM_CACHE="${OUTDIR}/npm-cache"
mkdir -p "$NPM_CACHE"

# Use DuckDuckGo HTML to avoid heavy JS and reduce variance
SEARCH_URL="https://duckduckgo.com/?q=${QUERY}&t=h_&ia=news"

# Run Playwright in Docker (pins Playwright version to match image)

docker run --rm \
  -v "$REPO_ROOT:/work" \
  -v "$OUTDIR:/out" \
  -v "$NPM_CACHE:/root/.npm" \
  -w /work \
  "$IMAGE" \
  bash -lc "npm i -D playwright@${PLAYWRIGHT_VERSION} >/dev/null 2>&1 && node /work/scripts/bench/playwright_capture.mjs '$SEARCH_URL' /out 'news-search-$RUNID'"
