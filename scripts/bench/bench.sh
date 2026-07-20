#!/usr/bin/env bash
set -euo pipefail

URL=${1:-"https://iosys.co.jp/items/other?type=1"}
OUTDIR=${2:-"/tmp/kwd-bench"}
RUNS=${3:-1}
SCRIPT_DIR=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
REPO_ROOT=$(cd "${SCRIPT_DIR}/../.." && pwd)
KWD_BIN="${REPO_ROOT}/bin/kwd"

if [[ ! -x "${KWD_BIN}" ]]; then
  KWD_BIN="${REPO_ROOT}/kwd"
fi

mkdir -p "$OUTDIR"

function estimate_tokens() {
  local bytes=$1
  echo $(( (bytes + 3) / 4 ))
}

function print_stat() {
  local label=$1
  local file=$2
  if [[ -f "$file" ]]; then
    local bytes
    bytes=$(wc -c < "$file" | tr -d ' ')
    local tokens
    tokens=$(estimate_tokens "$bytes")
    echo "$label bytes=$bytes tokens~=$tokens file=$file"
  else
    echo "$label missing file=$file"
  fi
}

# Ensure Chrome is running
"${KWD_BIN}" start >/dev/null 2>&1 || true

for i in $(seq 1 "$RUNS"); do
  echo "=== run $i ==="
  "${KWD_BIN}" goto "$URL" --wait load >/dev/null
  "${KWD_BIN}" read > "$OUTDIR/kwd-read-$i.json"
  print_stat "kwd_read" "$OUTDIR/kwd-read-$i.json"

  if command -v node >/dev/null 2>&1; then
    node "${REPO_ROOT}/scripts/bench/playwright_capture.mjs" "$URL" "$OUTDIR" "$i" || true
    print_stat "playwright_html" "$OUTDIR/playwright-html-$i.html"
    print_stat "playwright_text" "$OUTDIR/playwright-text-$i.txt"
  else
    echo "node not found: skipping Playwright benchmark"
  fi

done
