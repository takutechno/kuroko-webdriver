package vision_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/takutechno/kuroko-webdriver/pkg/vision"

	"github.com/chromedp/chromedp"
)

func TestExtractTextByXPathWithOptions(t *testing.T) {
	ctx, cancel := chromedp.NewContext(context.Background())
	defer cancel()
	ctx, cancel = context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	html := `data:text/html,<!DOCTYPE html><html><body>
<div class='row'> Hello   World </div>
<div class='row'> Hello World </div>
<div class='row'> Another line with many many many characters </div>
</body></html>`

	var resultJSON string
	err := chromedp.Run(ctx,
		chromedp.Navigate(html),
		chromedp.WaitVisible("body", chromedp.ByQuery),
		vision.ExtractTextByXPathWithOptions(&resultJSON, "//div[@class='row']", vision.ExtractTextOptions{
			MaxChars:       12,
			MaxNodes:       2,
			TrimWhitespace: true,
			Dedupe:         true,
		}),
	)
	if err != nil {
		if strings.Contains(err.Error(), "executable file not found") {
			t.Skipf("headless chrome is unavailable in this environment: %v", err)
		}
		t.Fatalf("extract failed: %v", err)
	}

	var out []map[string]interface{}
	if err := json.Unmarshal([]byte(resultJSON), &out); err != nil {
		t.Fatalf("invalid json: %v", err)
	}

	if len(out) != 2 {
		t.Fatalf("expected 2 nodes after dedupe+max-nodes, got %d", len(out))
	}
	if out[0]["text"] != "Hello World" {
		t.Fatalf("unexpected normalized text: %q", out[0]["text"])
	}
	if out[1]["text"] != "Another line" {
		t.Fatalf("unexpected max-chars text: %q", out[1]["text"])
	}
	if actionable, ok := out[0]["directly_actionable"].(bool); !ok || !actionable {
		t.Fatalf("expected top-level extract result to be directly actionable, got %#v", out[0]["directly_actionable"])
	}
	if framePath, ok := out[0]["frame_path"].([]interface{}); !ok || len(framePath) != 0 {
		t.Fatalf("expected empty frame_path, got %#v", out[0]["frame_path"])
	}
}
