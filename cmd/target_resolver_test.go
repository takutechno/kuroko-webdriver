package cmd

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/takutechno/kuroko-webdriver/pkg/browser"

	"github.com/chromedp/chromedp"
)

func TestResolveXPathByLabel(t *testing.T) {
	ctx, cancel := chromedp.NewContext(context.Background())
	defer cancel()
	ctx, cancel = context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	html := `<!doctype html><html><body>
	<label for="u1">Username</label><input id="u1" type="text" />
	</body></html>`
	dataURI := "data:text/html," + html

	if err := chromedp.Run(ctx,
		browser.Navigate(dataURI),
		chromedp.WaitVisible("body", chromedp.ByQuery),
	); err != nil {
		t.Fatalf("navigation failed: %v", err)
	}

	xp, err := resolveXPathByLabel(ctx, "Username", false, false)
	if err != nil {
		t.Fatalf("resolveXPathByLabel failed: %v", err)
	}
	if xp != "//input[@id='u1']" {
		t.Fatalf("unexpected xpath: %s", xp)
	}
}

func TestResolveXPathByLabel_ButtonText(t *testing.T) {
	ctx, cancel := chromedp.NewContext(context.Background())
	defer cancel()
	ctx, cancel = context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	html := `<!doctype html><html><body>
	<button id="submit-release" type="submit">Verify release</button>
	</body></html>`
	dataURI := "data:text/html," + html

	if err := chromedp.Run(ctx,
		browser.Navigate(dataURI),
		chromedp.WaitVisible("body", chromedp.ByQuery),
	); err != nil {
		t.Fatalf("navigation failed: %v", err)
	}

	xp, err := resolveXPathByLabel(ctx, "Verify release", false, false)
	if err != nil {
		t.Fatalf("resolveXPathByLabel failed: %v", err)
	}
	if xp != "//button[@id='submit-release']" {
		t.Fatalf("unexpected xpath: %s", xp)
	}
}

func TestResolveXPathByLabel_AmbiguousFailSafe(t *testing.T) {
	ctx, cancel := chromedp.NewContext(context.Background())
	defer cancel()
	ctx, cancel = context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	html := `<!doctype html><html><body>
	<label for="a1">Roaming Assist</label><input id="a1" type="checkbox" />
	<label for="a2">Roaming Assist</label><input id="a2" type="checkbox" />
	</body></html>`
	dataURI := "data:text/html," + html

	if err := chromedp.Run(ctx,
		browser.Navigate(dataURI),
		chromedp.WaitVisible("body", chromedp.ByQuery),
	); err != nil {
		t.Fatalf("navigation failed: %v", err)
	}

	_, err := resolveXPathByLabel(ctx, "Roaming Assist", false, false)
	if err == nil {
		t.Fatal("expected ambiguous match error")
	}
	msg := err.Error()
	if !strings.Contains(msg, "複数候補") {
		t.Fatalf("unexpected error: %v", err)
	}

	xp, err := resolveXPathByLabel(ctx, "Roaming Assist", false, true)
	if err != nil {
		t.Fatalf("resolve with first-match failed: %v", err)
	}
	if xp == "" {
		t.Fatal("expected resolved xpath")
	}
}
