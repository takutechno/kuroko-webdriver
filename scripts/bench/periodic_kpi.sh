#!/usr/bin/env bash
set -euo pipefail

URL="${1:-https://news.ycombinator.com}"
READ_XPATH="${2:-//tr[contains(@class,'athing')][position()<=10]}"
EXTRACT_XPATH="${3:-//a}"
OUTROOT="${4:-/tmp/kwd-kpi-history}"
KWD_BIN="${KWD_BIN:-./bin/kwd}"

ts="$(date +%Y%m%d-%H%M%S)"
run_dir="$OUTROOT/$ts"
mkdir -p "$run_dir"

bash scripts/bench/cost_safety_eval.sh "$URL" "$READ_XPATH" "$EXTRACT_XPATH" "$run_dir"

history_file="$OUTROOT/history.tsv"
if [[ ! -f "$history_file" ]]; then
  echo -e "timestamp\turl\tgoto_load_ms\tread_full_bytes\tread_scope_bytes\textract_bytes\tcapture_bytes\tread_full_tokens_est\tread_scope_tokens_est\textract_tokens_est" > "$history_file"
fi

metric() {
  awk -F '\t' -v k="$1" '$1==k {print $2}' "$run_dir/metrics.tsv"
}

echo -e "${ts}\t${URL}\t$(metric goto_load_ms)\t$(metric read_full_bytes)\t$(metric read_scope_bytes)\t$(metric extract_bytes)\t$(metric capture_bytes)\t$(metric read_full_tokens_est)\t$(metric read_scope_tokens_est)\t$(metric extract_tokens_est)" >> "$history_file"

echo "[DONE] KPI appended: $history_file"
echo "[INFO] Run artifacts: $run_dir"
