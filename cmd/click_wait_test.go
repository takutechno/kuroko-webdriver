package cmd

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/takutechno/kuroko-webdriver/pkg/browser"

	"github.com/chromedp/chromedp"
)

func TestWaitAfterClick_TextChangeTimeout(t *testing.T) {
	ctx, cancel := chromedp.NewContext(context.Background())
	defer cancel()
	ctx, cancel = context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	html := `<!doctype html><html><head><title>t1</title></head><body><div>hello</div></body></html>`
	dataURI := "data:text/html," + html
	if err := chromedp.Run(ctx,
		browser.Navigate(dataURI),
		chromedp.WaitVisible("body", chromedp.ByQuery),
	); err != nil {
		t.Fatalf("navigation failed: %v", err)
	}

	before, err := capturePostClickSnapshot(ctx)
	if err != nil {
		t.Fatalf("snapshot failed: %v", err)
	}

	spec := waitAfterSpec{mode: waitAfterTextChange, arg: "完了"}
	err = waitAfterClickWithTracker(ctx, spec, 300*time.Millisecond, 100*time.Millisecond, before, nil)
	if err == nil {
		t.Fatal("expected timeout error")
	}
	var te waitAfterTimeoutError
	if !errors.As(err, &te) {
		t.Fatalf("expected waitAfterTimeoutError, got: %v", err)
	}
}
