# OpenClaw Prompt Templates

These prompt templates help OpenClaw use `kwd` in a low-cost, scoped way.

## News Research

```text
Use the following rules.
- Prefer extract on the search results page and keep only the top 3 results
- Use read --xpath only for the article body on detail pages
- Reuse refs from read --refs for buttons and inputs when needed
- Use screenshots only as a last resort
- Output: title / summary / source URL
```

## Product Listing Extraction

```text
Use the following rules.
- Read only the product list scope with read --xpath
- Use extract to pull product name, price, and condition
- Limit the result to the top 10 items
- Output: product name / price / condition / URL
```

## Form Submission

```text
Use the following rules.
- Locate the form with read --xpath first
- Run type and click only after the target is clear
- Confirm the result with extract --xpath
- If the flow fails, re-read the page and resolve the target again
```

## UI Verification

```text
Use the following rules.
- Scope reads to the smallest relevant container
- Use capture --xpath only for the region that needs visual confirmation
- If there is a problem, summarize the visible differences as bullet points
```
