#!/usr/bin/env bash
set -euo pipefail

URL="${1:-https://news.ycombinator.com}"
READ_XPATH="${2:-//tr[contains(@class,'athing')][position()<=10]}"
EXTRACT_XPATH="${3:-//a}"
OUTDIR="${4:-/tmp/kwd-kpi}"
KWD_BIN="${KWD_BIN:-./bin/kwd}"

mkdir -p "$OUTDIR"

require_cmd() {
  command -v "$1" >/dev/null 2>&1 || {
    echo "missing command: $1" >&2
    exit 1
  }
}

require_cmd wc
require_cmd awk
require_cmd date

if [[ ! -x "$KWD_BIN" ]]; then
  echo "kwd binary not found: $KWD_BIN" >&2
  exit 1
fi

ms_now() {
  perl -MTime::HiRes=time -e 'printf "%.0f\n", time()*1000'
}

bytes_of() {
  wc -c < "$1" | tr -d ' '
}

token_est() {
  awk -v b="$1" 'BEGIN { printf "%.0f", b/4 }'
}

t0="$(ms_now)"
"$KWD_BIN" goto "$URL" --wait load >/dev/null
t1="$(ms_now)"
goto_ms="$((t1 - t0))"

"$KWD_BIN" read > "$OUTDIR/read-full.json"
"$KWD_BIN" read --xpath "$READ_XPATH" > "$OUTDIR/read-scope.json"
"$KWD_BIN" extract --xpath "$EXTRACT_XPATH" --max-chars 200 --max-nodes 30 --trim-whitespace --dedupe > "$OUTDIR/extract.json"
"$KWD_BIN" capture --xpath "$READ_XPATH" --output "$OUTDIR/capture.png" >/dev/null 2>&1 || true

read_full_bytes="$(bytes_of "$OUTDIR/read-full.json")"
read_scope_bytes="$(bytes_of "$OUTDIR/read-scope.json")"
extract_bytes="$(bytes_of "$OUTDIR/extract.json")"
capture_bytes=0
if [[ -f "$OUTDIR/capture.png" ]]; then
  capture_bytes="$(bytes_of "$OUTDIR/capture.png")"
fi

{
  echo -e "metric\tvalue"
  echo -e "url\t$URL"
  echo -e "goto_load_ms\t$goto_ms"
  echo -e "read_full_bytes\t$read_full_bytes"
  echo -e "read_scope_bytes\t$read_scope_bytes"
  echo -e "extract_bytes\t$extract_bytes"
  echo -e "capture_bytes\t$capture_bytes"
  echo -e "read_full_tokens_est\t$(token_est "$read_full_bytes")"
  echo -e "read_scope_tokens_est\t$(token_est "$read_scope_bytes")"
  echo -e "extract_tokens_est\t$(token_est "$extract_bytes")"
} > "$OUTDIR/metrics.tsv"

cat "$OUTDIR/metrics.tsv"
