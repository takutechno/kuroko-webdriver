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

func TestExtractSearchResults(t *testing.T) {
	ctx, cancel := chromedp.NewContext(context.Background())
	defer cancel()
	ctx, cancel = context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	html := `<!DOCTYPE html><html><head><title>OpenAI latest - Google Search</title></head><body>
<form><input name="q" value="OpenAI latest" /></form>
<div id="search">
  <div class="g">
    <a href="https://example.com/openai-update"><h3>OpenAI launches update</h3></a>
    <cite>Example News</cite>
    <div class="VwiC3b">First snippet from the news story.</div>
  </div>
  <div class="g">
    <a href="https://another.example.com/market-wrap"><h3>Market wraps latest AI move</h3></a>
    <cite>Another Source</cite>
    <div class="VwiC3b">Second snippet from another story.</div>
  </div>
  <div class="g">
    <a href="https://www.google.com/search?q=internal"><h3>Internal Google link</h3></a>
    <div class="VwiC3b">Should be skipped.</div>
  </div>
</div>
</body></html>`
	dataURI := "data:text/html," + url.PathEscape(html)

	var resultJSON string
	err := chromedp.Run(ctx,
		chromedp.Navigate(dataURI),
		chromedp.WaitVisible("body", chromedp.ByQuery),
		vision.ExtractSearchResults(&resultJSON, 10),
	)
	if err != nil {
		if strings.Contains(err.Error(), "executable file not found") {
			t.Skipf("headless chrome is unavailable in this environment: %v", err)
		}
		t.Fatalf("extract search results failed: %v", err)
	}

	var out struct {
		PageType string `json:"page_type"`
		Query    string `json:"query"`
		Results  []struct {
			Rank    int    `json:"rank"`
			Title   string `json:"title"`
			Href    string `json:"href"`
			Snippet string `json:"snippet"`
			Source  string `json:"source"`
		} `json:"results"`
	}
	if err := json.Unmarshal([]byte(resultJSON), &out); err != nil {
		t.Fatalf("invalid json: %v", err)
	}

	if out.PageType != "search" {
		t.Fatalf("expected page_type=search, got %q", out.PageType)
	}
	if out.Query != "OpenAI latest" {
		t.Fatalf("unexpected query: %q", out.Query)
	}
	if len(out.Results) != 2 {
		t.Fatalf("expected 2 search results, got %d", len(out.Results))
	}
	if out.Results[0].Href != "https://example.com/openai-update" {
		t.Fatalf("unexpected first href: %q", out.Results[0].Href)
	}
	if out.Results[0].Snippet == "" || out.Results[0].Source == "" {
		t.Fatalf("expected snippet/source to be populated: %#v", out.Results[0])
	}
}

func TestExtractSearchResultsWithOptions_FiltersDomainsAndPrefersSources(t *testing.T) {
	ctx, cancel := chromedp.NewContext(context.Background())
	defer cancel()
	ctx, cancel = context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	html := `<!DOCTYPE html><html><head><title>AI latest - Google Search</title></head><body>
<form><input name="q" value="AI latest" /></form>
<div id="search">
  <div class="g">
    <a href="https://www.youtube.com/watch?v=abc"><h3>YouTube video</h3></a>
    <cite>YouTube</cite>
    <div class="VwiC3b">Noise result that should be excluded.</div>
  </div>
  <div class="g">
    <a href="https://techcrunch.com/2026/03/21/example"><h3>TechCrunch ships example</h3></a>
    <cite>TechCrunch</cite>
    <time datetime="2026-03-21T10:00:00Z"></time>
    <div class="VwiC3b">TechCrunch snippet.</div>
  </div>
  <div class="g">
    <a href="https://www.reuters.com/world/example"><h3>Reuters example article</h3></a>
    <cite>Reuters</cite>
    <div class="VwiC3b">2026-03-20 Reuters snippet.</div>
  </div>
</div>
</body></html>`
	dataURI := "data:text/html," + url.PathEscape(html)

	var resultJSON string
	err := chromedp.Run(ctx,
		chromedp.Navigate(dataURI),
		chromedp.WaitVisible("body", chromedp.ByQuery),
		vision.ExtractSearchResultsWithOptions(&resultJSON, vision.SearchResultsOptions{
			MaxResults:      10,
			ExcludeDomains:  []string{"youtube.com"},
			PreferDomains:   []string{"reuters.com"},
			ExcludePatterns: []string{"noise result"},
		}),
	)
	if err != nil {
		if strings.Contains(err.Error(), "executable file not found") {
			t.Skipf("headless chrome is unavailable in this environment: %v", err)
		}
		t.Fatalf("extract search results with filters failed: %v", err)
	}

	var out struct {
		Results []struct {
			Rank                  int     `json:"rank"`
			Href                  string  `json:"href"`
			Domain                string  `json:"domain"`
			PublishedAt           string  `json:"published_at"`
			PublishedAtConfidence float64 `json:"published_at_confidence"`
		} `json:"results"`
	}
	if err := json.Unmarshal([]byte(resultJSON), &out); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if len(out.Results) != 2 {
		t.Fatalf("expected 2 filtered results, got %d", len(out.Results))
	}
	if out.Results[0].Domain != "reuters.com" {
		t.Fatalf("expected preferred domain first, got %#v", out.Results[0])
	}
	if out.Results[1].PublishedAt == "" || out.Results[1].PublishedAtConfidence <= 0 {
		t.Fatalf("expected published_at metadata for timed result, got %#v", out.Results[1])
	}
}
