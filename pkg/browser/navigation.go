package browser

import (
	"fmt"
	"net/url"

	"github.com/chromedp/chromedp"
)

// Navigate returns an action that navigates the current frame to the specified URL.
func Navigate(urlStr string) chromedp.Action {
	return chromedp.Navigate(urlStr)
}

// Search returns an action that navigates to a search engine query page.
// Supported engines: google (default), bing, perplexity.
func Search(query, engine string, news bool) chromedp.Action {
	searchURL := GetSearchURL(query, engine, news)
	return chromedp.Navigate(searchURL)
}

// GetSearchURL generates the search URL for the given engine and query.
func GetSearchURL(query, engine string, news bool) string {
	escapedQuery := url.QueryEscape(query)
	switch engine {
	case "bing":
		if news {
			return fmt.Sprintf("https://www.bing.com/news/search?q=%s", escapedQuery)
		}
		return fmt.Sprintf("https://www.bing.com/search?q=%s", escapedQuery)
	case "perplexity":
		return fmt.Sprintf("https://www.perplexity.ai/search?q=%s", escapedQuery)
	default: // google
		if news {
			return fmt.Sprintf("https://www.google.com/search?q=%s&tbm=nws", escapedQuery)
		}
		return fmt.Sprintf("https://www.google.com/search?q=%s", escapedQuery)
	}
}
