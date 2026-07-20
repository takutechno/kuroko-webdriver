# Use Cases and Failure Patterns

日本語: [usecases.ja.md](usecases.ja.md)

## Common Use Cases

- Extract the top candidates from a search results page, then inspect detail pages
- Fill out a form, submit it, and verify the result
- Navigate social or timeline-style sites with a human-authenticated session
- Compare products or other structured items across multiple pages

## Typical Failure Patterns

- Moving to the next action before an async update has finished after a click
- Acting on the wrong element because of an ambiguous label or broken XPath
- Missing iframe content and repeating discovery loops
- Overusing `capture`, which inflates token and time cost
- Running parallel actions in the same session and triggering navigation failures such as `ERR_ABORTED`

## Response Strategy

- Start with `read --summary` or a scoped read to understand page structure
- Confirm state after actions with `wait-after` and diff output
- Stop on ambiguous actions instead of guessing
- Keep `capture` as a bounded last resort
