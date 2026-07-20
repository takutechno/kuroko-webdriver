package vision_test

import (
	"context"
	"encoding/json"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/takutechno/kuroko-webdriver/pkg/vision"

	"github.com/chromedp/chromedp"
)

func TestExtractSummaryDetectsArticleSignals(t *testing.T) {
	ctx, cancel := chromedp.NewContext(context.Background())
	defer cancel()
	ctx, cancel = context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	html := `<!DOCTYPE html><html><head>
<title>Article Example</title>
<meta property="og:type" content="article">
<meta property="og:title" content="Example Headline">
<meta property="article:published_time" content="2026-03-21T10:00:00Z">
</head><body>
<main>
  <article>
    <h1>Example Headline</h1>
    <time datetime="2026-03-21T10:00:00Z">2026-03-21</time>
    <p>This is a long article body used to verify article classification. It contains enough text to look like a story rather than a homepage or list page.</p>
    <p>Additional article text continues here so that the summary extractor can build a useful preview.</p>
  </article>
</main>
</body></html>`

	dataURI := "data:text/html," + url.PathEscape(html)
	var resultJSON string
	err := chromedp.Run(ctx,
		chromedp.Navigate(dataURI),
		chromedp.WaitVisible("body", chromedp.ByQuery),
		vision.ExtractSummary(&resultJSON),
	)
	if err != nil {
		if strings.Contains(err.Error(), "executable file not found") {
			t.Skipf("headless chrome is unavailable in this environment: %v", err)
		}
		t.Fatalf("extract summary failed: %v", err)
	}

	var out struct {
		PageType    string `json:"page_type"`
		Blocked     bool   `json:"blocked"`
		Headline    string `json:"headline"`
		PublishedAt string `json:"published_at"`
		TextPreview string `json:"text_preview"`
	}
	if err := json.Unmarshal([]byte(resultJSON), &out); err != nil {
		t.Fatalf("invalid json: %v", err)
	}

	if out.PageType != "article" {
		t.Fatalf("expected article page type, got %q", out.PageType)
	}
	if out.Blocked {
		t.Fatalf("article page should not be blocked")
	}
	if out.Headline != "Example Headline" {
		t.Fatalf("unexpected headline: %q", out.Headline)
	}
	if out.PublishedAt != "2026-03-21T10:00:00Z" {
		t.Fatalf("unexpected published_at: %q", out.PublishedAt)
	}
	if out.TextPreview == "" {
		t.Fatalf("expected text preview")
	}
}

func TestExtractSummaryDetectsWaitingPage(t *testing.T) {
	ctx, cancel := chromedp.NewContext(context.Background())
	defer cancel()
	ctx, cancel = context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	html := `<!DOCTYPE html><html><head><title>Please wait...</title></head><body>
<main><h1>Please wait while we verify your browser</h1><p>Just a moment.</p></main>
</body></html>`

	dataURI := "data:text/html," + url.PathEscape(html)
	var resultJSON string
	err := chromedp.Run(ctx,
		chromedp.Navigate(dataURI),
		chromedp.WaitVisible("body", chromedp.ByQuery),
		vision.ExtractSummary(&resultJSON),
	)
	if err != nil {
		if strings.Contains(err.Error(), "executable file not found") {
			t.Skipf("headless chrome is unavailable in this environment: %v", err)
		}
		t.Fatalf("extract summary failed: %v", err)
	}

	var out struct {
		Blocked     bool   `json:"blocked"`
		BlockReason string `json:"block_reason"`
		PageType    string `json:"page_type"`
	}
	if err := json.Unmarshal([]byte(resultJSON), &out); err != nil {
		t.Fatalf("invalid json: %v", err)
	}

	if !out.Blocked {
		t.Fatalf("expected blocked=true")
	}
	if out.BlockReason != "waiting_page" {
		t.Fatalf("expected waiting_page, got %q", out.BlockReason)
	}
	if out.PageType != "unknown" {
		t.Fatalf("expected page_type=unknown for waiting page, got %q", out.PageType)
	}
}

func TestExtractSummaryClassifiesNewsArticleDespiteManyLinks(t *testing.T) {
	ctx, cancel := chromedp.NewContext(context.Background())
	defer cancel()
	ctx, cancel = context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	html := `<!DOCTYPE html><html><head>
<title>Reuters style article</title>
<meta property="og:type" content="article">
<meta property="og:title" content="Markets react to example event">
<script type="application/ld+json">
{"@context":"https://schema.org","@type":"NewsArticle","headline":"Markets react to example event","datePublished":"2026-03-21T10:00:00Z"}
</script>
</head><body>
<main>
  <article>
    <h1>Markets react to example event</h1>
    <time datetime="2026-03-21T10:00:00Z">2026-03-21</time>
    <p>This article body is intentionally long enough to look like a concrete report rather than a search result page. It contains several paragraphs of descriptive text about the event, the reaction, and the follow-up implications for companies and markets.</p>
    <p>Additional detail continues here so that the body length and preview heuristics clearly identify a full article page.</p>
    <p><a href="https://example.com/related1">Related 1</a> <a href="https://example.com/related2">Related 2</a> <a href="https://example.com/related3">Related 3</a></p>
  </article>
</main>
</body></html>`

	dataURI := "data:text/html," + url.PathEscape(html)
	var resultJSON string
	err := chromedp.Run(ctx,
		chromedp.Navigate(dataURI),
		chromedp.WaitVisible("body", chromedp.ByQuery),
		vision.ExtractSummary(&resultJSON),
	)
	if err != nil {
		if strings.Contains(err.Error(), "executable file not found") {
			t.Skipf("headless chrome is unavailable in this environment: %v", err)
		}
		t.Fatalf("extract summary failed: %v", err)
	}

	var out struct {
		PageType              string  `json:"page_type"`
		PublishedAt           string  `json:"published_at"`
		PublishedAtRaw        string  `json:"published_at_raw"`
		PublishedAtConfidence float64 `json:"published_at_confidence"`
	}
	if err := json.Unmarshal([]byte(resultJSON), &out); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if out.PageType != "news_article" {
		t.Fatalf("expected news_article page type, got %q", out.PageType)
	}
	if out.PublishedAt == "" || out.PublishedAtRaw == "" || out.PublishedAtConfidence < 0.9 {
		t.Fatalf("expected normalized published_at with confidence, got %#v", out)
	}
}
