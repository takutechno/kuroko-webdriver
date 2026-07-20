# OpenClaw Checklist for KWD

Use this checklist when running `kwd` through OpenClaw and trying to keep both cost and failure rate low.

## Before You Start

- [ ] Chrome is already running through `kwd start`
- [ ] The task scope is clear, such as search results, a detail page, or a form flow
- [ ] The expected output format is clear, such as title, summary, and source URL

## Reading Strategy

- [ ] Start with a scoped `read --xpath` instead of reading the whole page
- [ ] Switch to `extract --xpath` if plain text is enough
- [ ] Treat full-page `read` as a last resort

## Action Strategy

- [ ] Prefer elements marked `interactive=true`
- [ ] Consider `--wait visible` before clicking
- [ ] Re-read the relevant scope after an action to confirm state changes

## Search Tasks

- [ ] Use `extract` first on the results page
- [ ] Limit detailed follow-up to the top few candidates
- [ ] Read only the article body or relevant container on detail pages

## Capture Strategy

- [ ] Keep screenshots scoped with `capture --xpath`
- [ ] Treat full-page captures as a last resort

## Output

- [ ] Keep summaries short and structured
- [ ] Include URLs and sources explicitly
