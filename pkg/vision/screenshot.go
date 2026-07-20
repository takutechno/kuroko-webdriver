package vision

import (
	"context"
	"fmt"

	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
)

// ForceDeviceScaleFactor sets device scale factor while preserving current viewport size.
func ForceDeviceScaleFactor(scale float64) chromedp.Action {
	return chromedp.ActionFunc(func(ctx context.Context) error {
		var width int64
		var height int64
		if err := chromedp.Evaluate(`window.innerWidth`, &width).Do(ctx); err != nil {
			return err
		}
		if err := chromedp.Evaluate(`window.innerHeight`, &height).Do(ctx); err != nil {
			return err
		}
		if width <= 0 || height <= 0 {
			width = 1280
			height = 720
		}
		return chromedp.EmulateViewport(width, height, chromedp.EmulateScale(scale)).Do(ctx)
	})
}

// CaptureViewport captures a screenshot of the current viewport.
func CaptureViewport(res *[]byte) chromedp.Action {
	return chromedp.CaptureScreenshot(res)
}

// CaptureFullPage captures a full-page screenshot including content below the fold.
func CaptureFullPage(res *[]byte) chromedp.Action {
	return chromedp.FullScreenshot(res, 100) // 100% quality
}

// CaptureElementByXPath captures a screenshot of the element specified by XPath.
func CaptureElementByXPath(res *[]byte, xpath string) chromedp.Action {
	return chromedp.Screenshot(xpath, res, chromedp.BySearch)
}

// CaptureElementByXPathFit captures an element with padding and minimum size constraints.
func CaptureElementByXPathFit(res *[]byte, xpath string, padding, minWidth, minHeight int) chromedp.Action {
	return chromedp.ActionFunc(func(ctx context.Context) error {
		type rect struct {
			X  float64 `json:"x"`
			Y  float64 `json:"y"`
			W  float64 `json:"w"`
			H  float64 `json:"h"`
			VW float64 `json:"vw"`
			VH float64 `json:"vh"`
		}
		var r rect
		js := fmt.Sprintf(`(function() {
			const x = %q;
			const el = document.evaluate(x, document, null, XPathResult.FIRST_ORDERED_NODE_TYPE, null).singleNodeValue;
			if (!el) return {x:0,y:0,w:0,h:0,vw:window.innerWidth,vh:window.innerHeight};
			const b = el.getBoundingClientRect();
			return {x:b.x,y:b.y,w:b.width,h:b.height,vw:window.innerWidth,vh:window.innerHeight};
		})()`, xpath)
		if err := chromedp.Evaluate(js, &r).Do(ctx); err != nil {
			return err
		}
		if r.W <= 0 || r.H <= 0 {
			return fmt.Errorf("element rect is empty for xpath: %s", xpath)
		}

		pad := float64(padding)
		cw := maxFloat(r.W+pad*2, float64(minWidth))
		ch := maxFloat(r.H+pad*2, float64(minHeight))
		cx := r.X + r.W/2 - cw/2
		cy := r.Y + r.H/2 - ch/2

		if cx < 0 {
			cx = 0
		}
		if cy < 0 {
			cy = 0
		}
		if r.VW > 0 && cx+cw > r.VW {
			cw = r.VW - cx
		}
		if r.VH > 0 && cy+ch > r.VH {
			ch = r.VH - cy
		}
		if cw <= 0 || ch <= 0 {
			return fmt.Errorf("invalid clip size")
		}

		buf, err := page.CaptureScreenshot().
			WithFormat(page.CaptureScreenshotFormatPng).
			WithClip(&page.Viewport{
				X:      cx,
				Y:      cy,
				Width:  cw,
				Height: ch,
				Scale:  1,
			}).
			Do(ctx)
		if err != nil {
			return err
		}
		*res = buf
		return nil
	})
}

func maxFloat(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}
