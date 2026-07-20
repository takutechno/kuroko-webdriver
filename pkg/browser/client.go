package browser

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"time"

	"github.com/chromedp/cdproto/target"
	"github.com/chromedp/chromedp"
)

type TabSelectionError struct {
	RequestedIndex int      `json:"requested_index"`
	AvailableTabs  []Target `json:"available_tabs"`
}

func (e *TabSelectionError) Error() string {
	maxIndex := len(e.AvailableTabs) - 1
	if maxIndex < 0 {
		return fmt.Sprintf("タブインデックス %d は範囲外です (利用可能タブなし)", e.RequestedIndex)
	}
	return fmt.Sprintf("タブインデックス %d は範囲外です (0-%d)", e.RequestedIndex, maxIndex)
}

// NewRemoteContext creates a new context connected to a remote Chrome instance via WebSocket.
// The returned context is an allocator context, from which new tabs (tasks) can be created.
func NewRemoteContext(wsURL string) (context.Context, context.CancelFunc) {
	// Create an allocator context that connects to the remote browser.
	// This does not open a new tab immediately, allowing commands to manage their own tabs.
	return chromedp.NewRemoteAllocator(context.Background(), wsURL)
}

// Target represents a Chrome DevTools target (tab).
type Target struct {
	ID                   string `json:"id"`
	Type                 string `json:"type"`
	Title                string `json:"title"`
	URL                  string `json:"url"`
	WebSocketDebuggerURL string `json:"webSocketDebuggerUrl"`
}

type browserVersion struct {
	WebSocketDebuggerURL string `json:"webSocketDebuggerUrl"`
}

func getBrowserWebSocketURL(host string) (string, error) {
	resp, err := http.Get(fmt.Sprintf("http://%s/json/version", host))
	if err != nil {
		return "", fmt.Errorf("failed to get browser version: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}

	var v browserVersion
	if err := json.Unmarshal(body, &v); err != nil {
		return "", fmt.Errorf("failed to parse browser version: %w", err)
	}
	if v.WebSocketDebuggerURL == "" {
		return "", fmt.Errorf("browser WebSocket URL not found")
	}
	return v.WebSocketDebuggerURL, nil
}

func createNewTab(host, urlStr string) (*Target, error) {
	if urlStr == "" {
		urlStr = "about:blank"
	}
	req, err := http.NewRequest(http.MethodPut, fmt.Sprintf("http://%s/json/new?%s", host, url.QueryEscape(urlStr)), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to create new tab: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var t Target
	if err := json.Unmarshal(body, &t); err != nil {
		return nil, fmt.Errorf("failed to parse new tab response: %w", err)
	}
	if t.ID == "" {
		return nil, fmt.Errorf("new tab ID not found")
	}
	return &t, nil
}

func CreateTab(host, urlStr string) (*Target, error) {
	return createNewTab(host, urlStr)
}

// getAllTargets fetches all targets from Chrome DevTools Protocol
func getAllTargets(host string) ([]Target, error) {
	resp, err := http.Get(fmt.Sprintf("http://%s/json", host))
	if err != nil {
		return nil, fmt.Errorf("failed to get targets: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var targets []Target
	if err := json.Unmarshal(body, &targets); err != nil {
		return nil, fmt.Errorf("failed to parse targets: %w", err)
	}

	return targets, nil
}

// GetFirstPageTarget fetches the list of targets from Chrome and returns the first "page" target.
func GetFirstPageTarget(host string) (*Target, error) {
	targets, err := getAllTargets(host)
	if err != nil {
		return nil, err
	}

	for _, t := range targets {
		if t.Type == "page" {
			return &t, nil
		}
	}

	return nil, fmt.Errorf("no page target found")
}

// ListTabs returns all page targets (tabs) from Chrome.
func ListTabs(host string) ([]Target, error) {
	targets, err := getAllTargets(host)
	if err != nil {
		return nil, err
	}

	var pages []Target
	for _, t := range targets {
		if t.Type == "page" {
			pages = append(pages, t)
		}
	}

	// Stabilize ordering so tab index is consistent across commands.
	sort.Slice(pages, func(i, j int) bool {
		return pages[i].ID < pages[j].ID
	})

	return pages, nil
}

// GetTargetByID returns a specific target by its ID.
func GetTargetByID(host, targetID string) (*Target, error) {
	targets, err := getAllTargets(host)
	if err != nil {
		return nil, err
	}

	for _, t := range targets {
		if t.ID == targetID {
			return &t, nil
		}
	}

	return nil, fmt.Errorf("target with ID '%s' not found", targetID)
}

// AttachToFirstTab attaches to the first available page tab and returns a context for it.
func AttachToFirstTab(host string) (context.Context, context.CancelFunc, error) {
	t, err := GetFirstPageTarget(host)
	if err != nil {
		return nil, nil, err
	}

	browserWSURL, err := getBrowserWebSocketURL(host)
	if err != nil {
		return nil, nil, err
	}

	// Create a remote allocator connected to the browser
	allocCtx, allocCancel := chromedp.NewRemoteAllocator(context.Background(), browserWSURL)

	// Create a context that attaches to the existing target
	taskCtx, _ := chromedp.NewContext(allocCtx,
		chromedp.WithTargetID(target.ID(t.ID)),
	)

	// Detach without closing the tab.
	// taskCancel() may close the target depending on how it was created.
	combinedCancel := func() {
		allocCancel()
	}

	saveLastTargetID(t.ID)
	return taskCtx, combinedCancel, nil
}

// AttachToTab attaches to a specific tab by its ID and returns a context for it.
func AttachToTab(host, tabID string) (context.Context, context.CancelFunc, error) {
	t, err := GetTargetByID(host, tabID)
	if err != nil {
		return nil, nil, err
	}

	browserWSURL, err := getBrowserWebSocketURL(host)
	if err != nil {
		return nil, nil, err
	}

	// Create a remote allocator connected to the browser
	allocCtx, allocCancel := chromedp.NewRemoteAllocator(context.Background(), browserWSURL)

	// Create a context that attaches to the existing target
	taskCtx, _ := chromedp.NewContext(allocCtx,
		chromedp.WithTargetID(target.ID(t.ID)),
	)

	combinedCancel := func() {
		allocCancel()
	}

	saveLastTargetID(t.ID)
	return taskCtx, combinedCancel, nil
}

// AttachToTarget attaches to a target using its WebSocket URL.
// Note: This creates a new context which may create a new tab.
// For attaching to existing tabs, use AttachToFirstTab or AttachToTab instead.
func AttachToTarget(wsURL string) (context.Context, context.CancelFunc, error) {
	// Create a remote allocator using the WebSocket URL
	allocCtx, allocCancel := chromedp.NewRemoteAllocator(context.Background(), wsURL)

	// Create a context from the allocator
	taskCtx, taskCancel := chromedp.NewContext(allocCtx)

	// Combine cancels
	combinedCancel := func() {
		taskCancel()
		allocCancel()
	}

	return taskCtx, combinedCancel, nil
}

// AttachToTabByIndex attaches to a tab by its index (0-based).
// When preferLastUsed is true, the saved last-used tab is selected before the index fallback.
func AttachToTabByIndex(host string, index int, preferLastUsed bool) (context.Context, context.CancelFunc, error) {
	return AttachToTabByIndexWithFallback(host, index, preferLastUsed, false)
}

// AttachToTabByIndexWithFallback attaches to a tab by its index (0-based).
// When preferLastUsed is true, the saved last-used tab is selected before the index fallback.
// When fallbackFirst is true, an out-of-range explicit index falls back to the first available tab.
func AttachToTabByIndexWithFallback(host string, index int, preferLastUsed bool, fallbackFirst bool) (context.Context, context.CancelFunc, error) {
	tabs, err := ListTabs(host)
	if err != nil {
		return nil, nil, err
	}

	// Wait briefly for Chrome to expose page tabs after startup.
	if len(tabs) == 0 {
		for i := 0; i < 10; i++ {
			time.Sleep(200 * time.Millisecond)
			tabs, err = ListTabs(host)
			if err != nil {
				return nil, nil, err
			}
			if len(tabs) > 0 {
				break
			}
		}
	}

	if len(tabs) == 0 {
		newTab, err := createNewTab(host, "about:blank")
		if err != nil {
			return nil, nil, fmt.Errorf("タブ作成に失敗しました: %w", err)
		}
		return AttachToTab(host, newTab.ID)
	}

	if preferLastUsed {
		if lastID, err := loadLastTargetID(); err == nil && lastID != "" {
			if _, err := GetTargetByID(host, lastID); err == nil {
				return AttachToTab(host, lastID)
			}
			clearLastTargetID()
		}
	}

	if index < 0 || index >= len(tabs) {
		if fallbackFirst && len(tabs) > 0 {
			return AttachToTab(host, tabs[0].ID)
		}
		return nil, nil, &TabSelectionError{
			RequestedIndex: index,
			AvailableTabs:  tabs,
		}
	}

	return AttachToTab(host, tabs[index].ID)
}
