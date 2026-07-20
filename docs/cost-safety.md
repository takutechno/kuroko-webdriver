# Cost and Safety Metrics

日本語: [cost-safety.ja.md](cost-safety.ja.md)

Use these metrics to evaluate changes to `kwd`.

## Cost Metrics

- `cost_per_successful_task`: total cost per successful task
- `retry_count_p50/p95`: retry counts per task
- `token_bytes_total`: total JSON output size, with rough token estimate `bytes / 4`
- `model_tokens_total`: actual input plus output tokens reported by the model runtime
- `task_duration_p50/p95`: end-to-end task duration
- `capture_bytes_total`: total screenshot output size
- `capture_rate`: share of tasks that use `capture`

## Safety Metrics

- `ambiguous_target_reject_rate`: rate at which ambiguous targets are rejected by the fail-safe path
- `unsafe_action_block_rate`: rate at which unsafe actions are blocked
- `wrong_target_incident_count`: count of unintended element interactions
- `wait_timeout_rate`: rate of post-action wait timeouts
- `cross_context_misop_count`: count of misoperations caused by iframes or other browsing contexts

## Evaluation Principles

- Every feature addition should call out expected impact on these metrics, including possible regressions.
- Judge cost by full task completion, including retries, not by single-step success alone.
- Treat `bytes / 4` as a payload proxy. Use paired runtime usage data for model-token claims.
- When safety is unclear, prefer fail-safe behavior by default.

See [validation-methodology.md](validation-methodology.md) for the release gate and A/B record format.
