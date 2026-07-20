#!/usr/bin/env bash
set -euo pipefail

OUTDIR="${1:-/tmp/kwd-agent-eval}"
ADDR="${KWD_BENCH_ADDR:-127.0.0.1:18080}"
URL="http://${ADDR}/agent-eval.html"
KWD_BIN="${KWD_BIN:-./bin/kwd}"
MIN_REDUCTION_PCT="${KWD_MIN_PAYLOAD_REDUCTION_PCT:-80}"

require_cmd() {
  command -v "$1" >/dev/null 2>&1 || {
    echo "missing command: $1" >&2
    exit 1
  }
}

require_cmd awk
require_cmd curl
require_cmd find
require_cmd node
require_cmd perl
require_cmd rg
require_cmd wc

if [[ ! -x "${KWD_BIN}" ]]; then
  echo "kwd binary not found: ${KWD_BIN}" >&2
  exit 1
fi

if [[ -d "${OUTDIR}" && -n "$(find "${OUTDIR}" -mindepth 1 -print -quit)" ]]; then
  echo "output directory must be empty: ${OUTDIR}" >&2
  exit 1
fi
mkdir -p "${OUTDIR}/baseline" "${OUTDIR}/optimized"
node ./scripts/bench/fixture_server.mjs "${ADDR}" >"${OUTDIR}/fixture-server.log" 2>&1 &
server_pid=$!
trap 'kill "${server_pid}" >/dev/null 2>&1 || true' EXIT

for _ in $(seq 1 50); do
  if curl --fail --silent "http://${ADDR}/healthz" >/dev/null; then
    break
  fi
  sleep 0.1
done
curl --fail --silent "http://${ADDR}/healthz" >/dev/null
if ! kill -0 "${server_pid}" >/dev/null 2>&1; then
  echo "fixture server exited unexpectedly; see ${OUTDIR}/fixture-server.log" >&2
  exit 1
fi

if ! "${KWD_BIN}" doctor >/dev/null 2>&1; then
  "${KWD_BIN}" start --wait-ready-timeout 15s --retry 3 >/dev/null
fi

ms_now() {
  perl -MTime::HiRes=time -e 'printf "%.0f\n", time()*1000'
}

bytes_of_dir() {
  find "$1" -type f -name '*.json' -exec wc -c {} \; | awk '{ total += $1 } END { print total + 0 }'
}

token_est() {
  awk -v bytes="$1" 'BEGIN { printf "%.0f", bytes / 4 }'
}

baseline_start=$(ms_now)
echo "step=baseline"
"${KWD_BIN}" goto "${URL}" --wait load >/dev/null
"${KWD_BIN}" read >"${OUTDIR}/baseline/01-read-before.json"
"${KWD_BIN}" extract --xpath "//body" --max-chars 20000 --max-nodes 1 --trim-whitespace >"${OUTDIR}/baseline/02-page-text.json"
"${KWD_BIN}" type --xpath "//*[@id='verification-code']" --text "ALPHA-7" >"${OUTDIR}/baseline/03-type.json"
"${KWD_BIN}" click --xpath "//*[@id='verify-release']" --wait-after "text-change:Verification complete: ALPHA-7" --strict-wait >"${OUTDIR}/baseline/04-click.json"
"${KWD_BIN}" read >"${OUTDIR}/baseline/05-read-after.json"
baseline_end=$(ms_now)

optimized_start=$(ms_now)
echo "step=optimized"
"${KWD_BIN}" goto "${URL}" --wait load >/dev/null
"${KWD_BIN}" read --summary >"${OUTDIR}/optimized/01-summary.json"
"${KWD_BIN}" read --xpath "//*[@id='workspace']" --interactive-only --compact --max-depth 4 --refs >"${OUTDIR}/optimized/02-controls.json"
"${KWD_BIN}" extract --xpath "//*[@id='release-notes']" --max-chars 300 --max-nodes 5 --trim-whitespace --dedupe >"${OUTDIR}/optimized/03-release.json"

input_ref=$(node -e 'const d=JSON.parse(require("fs").readFileSync(process.argv[1],"utf8"));const n=d.nodes.find((v)=>v.xpath.includes("verification-code"));if(!n?.ref)process.exit(1);process.stdout.write(n.ref)' "${OUTDIR}/optimized/02-controls.json")

"${KWD_BIN}" type --ref "${input_ref}" --text "ALPHA-7" >"${OUTDIR}/optimized/04-type.json"
"${KWD_BIN}" read --xpath "//*[@id='verification-form']" --interactive-only --compact --max-depth 3 --refs >"${OUTDIR}/optimized/05-controls-after-type.json"
button_ref=$(node -e 'const d=JSON.parse(require("fs").readFileSync(process.argv[1],"utf8"));const n=d.nodes.find((v)=>v.xpath.includes("verify-release"));if(!n?.ref)process.exit(1);process.stdout.write(n.ref)' "${OUTDIR}/optimized/05-controls-after-type.json")
"${KWD_BIN}" click --ref "${button_ref}" --wait-after "text-change:Verification complete: ALPHA-7" --strict-wait >"${OUTDIR}/optimized/06-click.json"
"${KWD_BIN}" extract --xpath "//*[@id='verification-result']" --max-chars 100 --max-nodes 1 --trim-whitespace >"${OUTDIR}/optimized/07-result.json"
optimized_end=$(ms_now)

echo "step=checks"
rg -q "READY-42" "${OUTDIR}/baseline/02-page-text.json"
rg -q "Verification complete: ALPHA-7" "${OUTDIR}/baseline/05-read-after.json"
rg -q "READY-42" "${OUTDIR}/optimized/03-release.json"
rg -q "Verification complete: ALPHA-7" "${OUTDIR}/optimized/07-result.json"
echo "step=metrics"

baseline_bytes=$(bytes_of_dir "${OUTDIR}/baseline")
optimized_bytes=$(bytes_of_dir "${OUTDIR}/optimized")
reduction_pct=$(awk -v baseline="${baseline_bytes}" -v optimized="${optimized_bytes}" 'BEGIN { printf "%.1f", (baseline - optimized) * 100 / baseline }')
if ! awk -v actual="${reduction_pct}" -v minimum="${MIN_REDUCTION_PCT}" 'BEGIN { exit !(actual >= minimum) }'; then
  echo "payload reduction ${reduction_pct}% is below required ${MIN_REDUCTION_PCT}%" >&2
  exit 1
fi

{
  echo -e "metric\tbaseline\toptimized"
  echo -e "success\t1\t1"
  echo -e "tool_calls\t5\t7"
  echo -e "duration_ms\t$((baseline_end - baseline_start))\t$((optimized_end - optimized_start))"
  echo -e "payload_bytes\t${baseline_bytes}\t${optimized_bytes}"
  echo -e "payload_tokens_est\t$(token_est "${baseline_bytes}")\t$(token_est "${optimized_bytes}")"
  echo -e "payload_reduction_pct\t0\t${reduction_pct}"
  echo -e "minimum_payload_reduction_pct\t0\t${MIN_REDUCTION_PCT}"
} >"${OUTDIR}/metrics.tsv"

cat "${OUTDIR}/metrics.tsv"
echo "artifacts=${OUTDIR}"
