# Benchmark Guide (kwd vs Playwright)

This guide provides a repeatable way to compare data volume (approx token cost)
for the same page using two approaches:

- kwd read (DOM-distilled JSON)
- kwd extract (innerText-only JSON)
- Playwright (HTML and innerText)

## Prerequisites
- Chrome installed
- kwd built: `go build -o kwd`
- Docker installed (recommended for Playwright)

## Run (kwd + Playwright via Docker)

```bash
./scripts/bench/bench.sh "https://iosys.co.jp/items/other?type=1" /tmp/kwd-bench 1
./scripts/bench/playwright_docker.sh "https://iosys.co.jp/items/other?type=1" /tmp/kwd-bench 1
```

Arguments:
1. URL (default: iosys limit page)
2. Output directory (default: /tmp/kwd-bench)
3. Runs (default: 1)

## Optional: Playwright via local Node
- Install: `npm i -D playwright`
- The bench script auto-detects `node`

## Output
Each run prints approximate sizes:
- `kwd_read` = bytes and token estimate for `kwd read`
- `playwright_html` = bytes and token estimate for `page.content()`
- `playwright_text` = bytes and token estimate for `document.body.innerText`

Token estimate is `bytes / 4`.

This estimate is a payload proxy, not measured model usage. For functional agent
validation and paired A/B evaluation with actual model usage, see
[`docs/validation-methodology.md`](docs/validation-methodology.md).

## Deterministic agent workflow

Run a local fixture that checks page understanding, ref-based interaction, result
verification, and full-read versus scoped payload size:

```bash
go build -o bin/kwd .
npm run bench:agent-payload -- /tmp/kwd-agent-eval
```

The output includes correctness, duration, total JSON payload bytes, approximate
payload tokens, and the optimized payload reduction percentage. The command fails
if the reduction is below 80%; override this regression threshold with
`KWD_MIN_PAYLOAD_REDUCTION_PCT` when intentionally changing the fixture or output.

## Recommended experiments
- `kwd read --xpath` to scope to item list
- `kwd extract --xpath` to return only innerText

---

# News Benchmark ("OpenClaw latest news")

This benchmark simulates a real task: "Find the latest OpenClaw news".
We compare the **search results page payload size** for kwd vs Playwright.

## kwd (search + read)

```bash
./scripts/bench/news_kwd.sh "OpenClaw 最新 ニュース" /tmp/kwd-bench 1
```

Outputs:
- `/tmp/kwd-bench/news-kwd-search-1.json`

## Playwright (search + HTML/text)

```bash
./scripts/bench/news_playwright.sh "OpenClaw 最新 ニュース" /tmp/kwd-bench 1
```

Outputs:
- `/tmp/kwd-bench/playwright-html-news-search-1.html`
- `/tmp/kwd-bench/playwright-text-news-search-1.txt`

## Next step for article pages

Once you pick the top 3 URLs from the search results:
- kwd: use `kwd read --xpath` or `kwd extract --xpath` on each article page
- Playwright: capture `page.content()` and/or `innerText`

This keeps the benchmark consistent and measurable.

---

# Cost/Safety KPI Evaluation

総コストと安全性を評価するため、次のスクリプトを追加:

```bash
./scripts/bench/cost_safety_eval.sh "https://news.ycombinator.com" "//tr[contains(@class,'athing')][position()<=10]" "//a" /tmp/kwd-kpi
```

引数:
1. URL
2. `read --xpath` 用 XPath（範囲限定）
3. `extract --xpath` 用 XPath
4. 出力ディレクトリ（省略時 `/tmp/kwd-kpi`）

出力:
- `metrics.tsv`
  - `goto_load_ms`
  - `read_full_bytes`, `read_scope_bytes`, `extract_bytes`, `capture_bytes`
  - `read_full_tokens_est`, `read_scope_tokens_est`, `extract_tokens_est`
- 実データ:
  - `read-full.json`
  - `read-scope.json`
  - `extract.json`
  - `capture.png`

この評価は、`capture` 乱用によるコスト増や、範囲指定による削減効果を比較する基礎データとして使う。

## Periodic KPI (履歴蓄積)

定期実行で時系列を残す場合:

```bash
./scripts/bench/periodic_kpi.sh "https://news.ycombinator.com" "//tr[contains(@class,'athing')][position()<=10]" "//a" /tmp/kwd-kpi-history
```

出力:
- `/tmp/kwd-kpi-history/<timestamp>/metrics.tsv`
- `/tmp/kwd-kpi-history/history.tsv`（追記形式の集計）
