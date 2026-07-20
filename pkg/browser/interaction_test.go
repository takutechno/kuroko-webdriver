package browser_test

import (
	"context"
	"testing"
	"time"

	"github.com/takutechno/kuroko-webdriver/pkg/browser"

	"github.com/chromedp/chromedp"
)

func TestInteraction(t *testing.T) {
	// Setup headless
	ctx, cancel := chromedp.NewContext(context.Background())
	defer cancel()
	ctx, cancel = context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	// Use a data URI to test interaction without external network
	html := `
	<!DOCTYPE html>
	<html>
	<body>
		<input id="input1" type="text" />
		<button id="btn1" onclick="document.title='Clicked'">Click Me</button>
	</body>
	</html>
	`
	// Simple data URI
	// Note: encoded correctly
	// < -> %3C, > -> %3E, space -> %20
	// But minimal is fine.
	// Actually, easier to Navigate to about:blank then document.write like in dom_test.go
	// But let's try direct Navigate with data:
	// data:text/html,encoded

	err := chromedp.Run(ctx,
		chromedp.Navigate("about:blank"),
		chromedp.ActionFunc(func(ctx context.Context) error {
			return chromedp.Evaluate("document.write(`"+html+"`)", nil).Do(ctx)
		}),
		chromedp.WaitVisible("#btn1", chromedp.ByQuery),
	)
	if err != nil {
		t.Fatalf("Setup failed: %v", err)
	}

	// 1. Test Type
	xpathInput := "//input[@id='input1']"
	textToType := "Hello World"
	err = chromedp.Run(ctx,
		browser.Type(xpathInput, textToType),
	)
	if err != nil {
		t.Fatalf("Type failed: %v", err)
	}

	var inputValue string
	err = chromedp.Run(ctx,
		chromedp.Value(xpathInput, &inputValue, chromedp.BySearch),
	)
	if err != nil {
		t.Fatalf("GetValue failed: %v", err)
	}
	if inputValue != textToType {
		t.Errorf("Expected input value %q, got %q", textToType, inputValue)
	}

	// 2. Test Click
	xpathBtn := "//button[@id='btn1']"
	err = chromedp.Run(ctx,
		browser.Click(xpathBtn),
	)
	if err != nil {
		t.Fatalf("Click failed: %v", err)
	}

	// Verify title changed
	var title string
	err = chromedp.Run(ctx,
		chromedp.Title(&title),
	)
	if err != nil {
		t.Fatalf("GetTitle failed: %v", err)
	}

	if title != "Clicked" {
		t.Errorf("Expected title 'Clicked', got %q", title)
	}
}
