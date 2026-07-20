package vision

import (
	"bytes"
	"context"
	"image"
	_ "image/png"
	"net/url"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
)

func TestCaptureElementByXPathFit_MinSize(t *testing.T) {
	ctx, cancel := chromedp.NewContext(context.Background())
	defer cancel()
	ctx, cancel = context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	html := `<!doctype html><html><body style="margin:40px">
	<div id="tiny" style="width:64px;height:18px;border:1px solid #333;font-size:10px">tiny text</div>
	</body></html>`
	dataURI := "data:text/html," + url.PathEscape(html)

	if err := chromedp.Run(ctx,
		chromedp.Navigate(dataURI),
		chromedp.WaitVisible("#tiny", chromedp.ByQuery),
	); err != nil {
		t.Fatalf("navigation failed: %v", err)
	}

	var buf []byte
	if err := chromedp.Run(ctx,
		CaptureElementByXPathFit(&buf, "//*[@id='tiny']", 16, 320, 180),
	); err != nil {
		t.Fatalf("CaptureElementByXPathFit failed: %v", err)
	}
	if len(buf) == 0 {
		t.Fatal("empty screenshot buffer")
	}

	cfg, _, err := image.DecodeConfig(bytes.NewReader(buf))
	if err != nil {
		t.Fatalf("decode config failed: %v", err)
	}
	if cfg.Width < 320 || cfg.Height < 180 {
		t.Fatalf("expected at least 320x180, got %dx%d", cfg.Width, cfg.Height)
	}
}
