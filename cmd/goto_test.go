package cmd

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
)

func TestRunGotoNavigation_WaitsForNetworkIdle(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(`<!doctype html><html><head><title>start</title></head><body>
<script>
window.addEventListener('load', async () => {
  await fetch('/slow');
  document.title = 'done';
});
</script>
ready
</body></html>`))
		case "/slow":
			time.Sleep(900 * time.Millisecond)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"ok":true}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	ctx, cancel := chromedp.NewContext(context.Background())
	defer cancel()
	ctx, cancel = context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	start := time.Now()
	if err := runGotoNavigation(ctx, srv.URL, "networkidle"); err != nil {
		t.Fatalf("runGotoNavigation failed: %v", err)
	}

	var title string
	if err := chromedp.Run(ctx, chromedp.Title(&title)); err != nil {
		t.Fatalf("failed to read title: %v", err)
	}
	if title != "done" {
		t.Fatalf("expected network idle wait to observe async completion, got title %q", title)
	}
	if time.Since(start) < 800*time.Millisecond {
		t.Fatalf("expected network idle wait to block for async fetch, elapsed=%s", time.Since(start))
	}
}
