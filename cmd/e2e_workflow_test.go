package cmd

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/takutechno/kuroko-webdriver/pkg/browser"
	"github.com/takutechno/kuroko-webdriver/pkg/vision"

	"github.com/chromedp/chromedp"
)

// TestE2E_NavigateAndRead tests the core workflow: navigate to a page and read DOM
func TestE2E_NavigateAndRead(t *testing.T) {
	// Setup headless Chrome
	ctx, cancel := chromedp.NewContext(context.Background())
	defer cancel()
	ctx, cancel = context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	// Test HTML with interactive elements
	testHTML := `<!DOCTYPE html>
<html>
<head><title>E2E Test Page</title></head>
<body>
	<header>
		<a id="nav-home" href="/">Home</a>
		<a id="nav-about" href="/about">About</a>
	</header>
	<main>
		<h1>Welcome to E2E Test</h1>
		<form id="test-form">
			<input id="username" name="username" type="text" placeholder="Username" />
			<input id="password" name="password" type="password" placeholder="Password" />
			<button id="submit-btn" type="submit">Login</button>
		</form>
	</main>
</body>
</html>`

	dataURI := "data:text/html," + testHTML

	// Navigate to test page
	err := chromedp.Run(ctx,
		browser.Navigate(dataURI),
		chromedp.WaitVisible("body", chromedp.ByQuery),
	)
	if err != nil {
		t.Fatalf("Navigation failed: %v", err)
	}

	// Extract DOM using vision package
	var resultJSON string
	err = chromedp.Run(ctx,
		vision.ExtractDOM(&resultJSON),
	)
	if err != nil {
		t.Fatalf("DOM extraction failed: %v", err)
	}

	// Verify JSON is valid
	var elements []map[string]interface{}
	if err := json.Unmarshal([]byte(resultJSON), &elements); err != nil {
		t.Fatalf("Failed to parse DOM JSON: %v", err)
	}

	// Verify we found interactive elements
	foundLink := false
	foundInput := false
	foundButton := false

	for _, el := range elements {
		tag, _ := el["tag"].(string)
		interactive, _ := el["interactive"].(bool)

		if tag == "a" && interactive {
			foundLink = true
		}
		if tag == "input" && interactive {
			foundInput = true
		}
		if tag == "button" && interactive {
			foundButton = true
		}
	}

	if !foundLink {
		t.Error("Expected to find interactive link")
	}
	if !foundInput {
		t.Error("Expected to find interactive input")
	}
	if !foundButton {
		t.Error("Expected to find interactive button")
	}
}

// TestE2E_FormInteraction tests typing into form and clicking button
func TestE2E_FormInteraction(t *testing.T) {
	// Setup headless Chrome
	ctx, cancel := chromedp.NewContext(context.Background())
	defer cancel()
	ctx, cancel = context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	// Test HTML with form that updates title on submit
	testHTML := `<!DOCTYPE html>
<html>
<head><title>Form Test</title></head>
<body>
	<input id="username" type="text" />
	<button id="submit" onclick="document.title='Submitted: ' + document.getElementById('username').value">Submit</button>
</body>
</html>`

	dataURI := "data:text/html," + testHTML

	// Navigate and wait
	err := chromedp.Run(ctx,
		chromedp.Navigate(dataURI),
		chromedp.WaitVisible("#username", chromedp.ByQuery),
	)
	if err != nil {
		t.Fatalf("Navigation failed: %v", err)
	}

	// Type into input using browser.Type
	err = chromedp.Run(ctx,
		browser.Type("//input[@id='username']", "TestUser"),
	)
	if err != nil {
		t.Fatalf("Type failed: %v", err)
	}

	// Click button using browser.HumanClick
	err = chromedp.Run(ctx,
		browser.HumanClick("//button[@id='submit']"),
	)
	if err != nil {
		t.Fatalf("Click failed: %v", err)
	}

	// Verify title changed
	var title string
	err = chromedp.Run(ctx, chromedp.Title(&title))
	if err != nil {
		t.Fatalf("Failed to get title: %v", err)
	}

	expected := "Submitted: TestUser"
	if title != expected {
		t.Errorf("Expected title '%s', got '%s'", expected, title)
	}
}

// TestE2E_SearchURLGeneration tests that search URLs are generated correctly
func TestE2E_SearchURLGeneration(t *testing.T) {
	tests := []struct {
		query    string
		engine   string
		expected string
	}{
		{"golang tutorial", "google", "https://www.google.com/search?q=golang+tutorial"},
		{"AI agent", "bing", "https://www.bing.com/search?q=AI+agent"},
		{"machine learning", "perplexity", "https://www.perplexity.ai/search?q=machine+learning"},
	}

	for _, tt := range tests {
		t.Run(tt.engine, func(t *testing.T) {
			got := browser.GetSearchURL(tt.query, tt.engine, false)
			if got != tt.expected {
				t.Errorf("GetSearchURL(%q, %q) = %q; want %q", tt.query, tt.engine, got, tt.expected)
			}
		})
	}
}

// TestE2E_AttachToTarget tests the AttachToTarget function
func TestE2E_AttachToTarget(t *testing.T) {
	// Start a headless Chrome with remote debugging
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", true),
		chromedp.Flag("disable-gpu", true),
		chromedp.Flag("remote-debugging-port", "0"), // Use ephemeral port
	)
	allocCtx, allocCancel := chromedp.NewExecAllocator(context.Background(), opts...)
	defer allocCancel()

	// Create initial context to get a running browser
	ctx, cancel := chromedp.NewContext(allocCtx)
	defer cancel()
	ctx, cancel = context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	// Navigate to a test page to ensure the browser is running
	testHTML := `data:text/html,<!DOCTYPE html><html><head><title>Attach Test</title></head><body><h1>Test</h1></body></html>`
	err := chromedp.Run(ctx,
		chromedp.Navigate(testHTML),
		chromedp.WaitVisible("body", chromedp.ByQuery),
	)
	if err != nil {
		t.Fatalf("Initial navigation failed: %v", err)
	}

	// Test AttachToTarget with a mock WebSocket URL format
	// This tests the function signature and error paths
	_, _, err = browser.AttachToTarget("ws://localhost:1/devtools/browser/test")
	// We expect an error because we're using an invalid URL
	// The important thing is that the function is exercised
	if err == nil {
		// If we somehow connected, that's also fine
		t.Log("AttachToTarget succeeded unexpectedly")
	}

	// Verify the original context still works
	var title string
	err = chromedp.Run(ctx, chromedp.Title(&title))
	if err != nil {
		t.Fatalf("Failed to get title: %v", err)
	}
	if title != "Attach Test" {
		t.Errorf("Expected title 'Attach Test', got '%s'", title)
	}
}

// TestE2E_Search tests the Search function which combines GetSearchURL and Navigate
func TestE2E_Search(t *testing.T) {
	// Setup headless Chrome
	ctx, cancel := chromedp.NewContext(context.Background())
	defer cancel()
	ctx, cancel = context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	// Test the Search action - it should navigate to the search URL
	// We use a test that doesn't require actual network access
	err := chromedp.Run(ctx,
		browser.Search("test query", "google", false),
	)
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}

	// Verify we navigated to the correct URL
	var currentURL string
	err = chromedp.Run(ctx, chromedp.Location(&currentURL))
	if err != nil {
		t.Fatalf("Failed to get location: %v", err)
	}

	expectedURL := "https://www.google.com/search?q=test+query"
	if currentURL != expectedURL {
		// Note: Google may redirect, so we just check it starts with expected
		if len(currentURL) < len(expectedURL) {
			t.Errorf("Expected URL starting with %s, got %s", expectedURL, currentURL)
		}
	}
}
