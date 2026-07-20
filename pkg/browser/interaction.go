package browser

import (
	"github.com/chromedp/chromedp"
)

// Click returns an action that clicks on the element specified by the xpath.
func Click(xpath string) chromedp.Action {
	return chromedp.Click(xpath, chromedp.BySearch)
}

// Type returns an action that types the text into the element specified by the xpath.
func Type(xpath, text string) chromedp.Action {
	return chromedp.Tasks{
		chromedp.Focus(xpath, chromedp.BySearch),
		chromedp.SendKeys(xpath, text, chromedp.BySearch),
	}
}
