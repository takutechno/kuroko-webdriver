#!/usr/bin/env bash
set -euo pipefail

QUERY=${1:-"OpenClaw 最新 ニュース"}
OUTDIR=${2:-"/tmp/kwd-bench"}
RUNID=${3:-1}
ENGINE=${4:-"google"}

mkdir -p "$OUTDIR"

# Ensure Chrome is running
./kwd start >/dev/null 2>&1 || true

# Search
./kwd search "$QUERY" --engine "$ENGINE" >/dev/null

# Read search results (full)
./kwd read > "$OUTDIR/news-kwd-search-$RUNID.json"

# NOTE: The next steps (top 3 URLs + article extraction) are intentionally
# manual at this stage, because we compare only data volume and structure.
# Use read --xpath or extract --xpath for each article page once URLs are chosen.
