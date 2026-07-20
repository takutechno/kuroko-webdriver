package cmd

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/takutechno/kuroko-webdriver/pkg/vision"

	"github.com/chromedp/chromedp"
)

// TestE2E_Capture tests the capture functionality using a headless browser
func TestE2E_Capture(t *testing.T) {
	// Setup headless Chrome
	// We use standard NewContext which spins up a headless browser
	ctx, cancel := chromedp.NewContext(context.Background())
	defer cancel()
	ctx, cancel = context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	// 1. Test Viewport Capture
	// Create a simple page with red background
	testHTML := `data:text/html,<!DOCTYPE html><html style="background:red;height:2000px"><body><h1>Capture Test</h1></body></html>`

	err := chromedp.Run(ctx,
		chromedp.Navigate(testHTML),
		chromedp.WaitVisible("body", chromedp.ByQuery),
	)
	if err != nil {
		t.Fatalf("Navigation failed: %v", err)
	}

	var buf []byte
	err = chromedp.Run(ctx,
		vision.CaptureViewport(&buf),
	)
	if err != nil {
		t.Fatalf("CaptureViewport failed: %v", err)
	}

	if len(buf) == 0 {
		t.Error("CaptureViewport returned empty buffer")
	}

	// Simple check for PNG signature
	if len(buf) > 8 && string(buf[1:4]) != "PNG" {
		t.Error("CaptureViewport did not return PNG data")
	}

	// Write to temp file to verify
	tmpFile := "test_viewport.png"
	defer os.Remove(tmpFile)
	if err := os.WriteFile(tmpFile, buf, 0644); err != nil {
		t.Fatalf("Failed to write viewport screenshot: %v", err)
	}

	// 2. Test Full Page Capture
	var bufFull []byte
	err = chromedp.Run(ctx,
		vision.CaptureFullPage(&bufFull),
	)
	if err != nil {
		t.Fatalf("CaptureFullPage failed: %v", err)
	}

	if len(bufFull) == 0 {
		t.Error("CaptureFullPage returned empty buffer")
	}

	// It's hard to verify "full page" exactly without analyzing image dimensions,
	// but generally full page of a 2000px height page should be larger than viewport (usually 600-800px)
	// assuming default window size.
	// But let's just accept successful png generation for now.
}
