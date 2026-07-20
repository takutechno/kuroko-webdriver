package browser_test

import (
	"context"
	"testing"
	"time"

	"github.com/takutechno/kuroko-webdriver/pkg/browser"

	"github.com/chromedp/chromedp"
)

func TestNavigate(t *testing.T) {
	// Setup headless
	ctx, cancel := chromedp.NewContext(context.Background())
	defer cancel()
	ctx, cancel = context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	// Use data URI instead of external site to avoid network dependency
	dataURI := `data:text/html,<!DOCTYPE html><html><head><title>Test Page</title></head><body><h1>Hello</h1></body></html>`

	err := chromedp.Run(ctx,
		browser.Navigate(dataURI),
		chromedp.WaitVisible("body", chromedp.ByQuery),
	)
	if err != nil {
		t.Fatalf("Navigate failed: %v", err)
	}

	var title string
	err = chromedp.Run(ctx, chromedp.Title(&title))
	if err != nil {
		t.Fatalf("Failed to get title: %v", err)
	}

	if title != "Test Page" {
		t.Errorf("Expected title 'Test Page', got '%s'", title)
	}
}

// Note: TestSearch is not included because Search() is a simple composition of
// Navigate() and GetSearchURL(). Both are tested independently.
// Testing Search() would require network access to actual search engines,
// which may trigger CAPTCHAs or rate limiting.

func TestSearchURL(t *testing.T) {
	tests := []struct {
		query    string
		engine   string
		expected string
	}{
		{"golang chromedp", "google", "https://www.google.com/search?q=golang+chromedp"},
		{"hello world", "bing", "https://www.bing.com/search?q=hello+world"},
		{"ai agent", "perplexity", "https://www.perplexity.ai/search?q=ai+agent"},
		{"default engine", "", "https://www.google.com/search?q=default+engine"},
	}

	for _, tt := range tests {
		got := browser.GetSearchURL(tt.query, tt.engine, false)
		if got != tt.expected {
			t.Errorf("GetSearchURL(%q, %q) = %q; want %q", tt.query, tt.engine, got, tt.expected)
		}
	}
}

func TestSearchURL_EdgeCases(t *testing.T) {
	tests := []struct {
		name     string
		query    string
		engine   string
		expected string
	}{
		{"empty query", "", "google", "https://www.google.com/search?q="},
		{"special characters", "hello & world", "google", "https://www.google.com/search?q=hello+%26+world"},
		{"unicode", "こんにちは", "google", "https://www.google.com/search?q=%E3%81%93%E3%82%93%E3%81%AB%E3%81%A1%E3%81%AF"},
		{"unknown engine defaults to google", "test", "unknown", "https://www.google.com/search?q=test"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := browser.GetSearchURL(tt.query, tt.engine, false)
			if got != tt.expected {
				t.Errorf("GetSearchURL(%q, %q) = %q; want %q", tt.query, tt.engine, got, tt.expected)
			}
		})
	}
}

func TestSearchURL_GoogleNews(t *testing.T) {
	got := browser.GetSearchURL("latest ai news", "google", true)
	want := "https://www.google.com/search?q=latest+ai+news&tbm=nws"
	if got != want {
		t.Fatalf("GetSearchURL(news) = %q; want %q", got, want)
	}
}
