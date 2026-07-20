package cmd

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/chromedp"
)

type waitAfterMode int

const (
	waitAfterNone waitAfterMode = iota
	waitAfterDOMStable
	waitAfterSelector
	waitAfterXPath
	waitAfterTextChange
	waitAfterNetworkIdle
)

type waitAfterSpec struct {
	mode waitAfterMode
	arg  string
}

type postClickSnapshot struct {
	bodyTextLen int
	title       string
	url         string
}

type waitAfterTimeoutError struct {
	mode string
}

func (e waitAfterTimeoutError) Error() string {
	return fmt.Sprintf("wait_after_timeout(%s)", e.mode)
}

func parseWaitAfter(raw string) (waitAfterSpec, error) {
	v := strings.TrimSpace(raw)
	if v == "" || v == "none" {
		return waitAfterSpec{mode: waitAfterNone}, nil
	}
	switch {
	case v == "dom-stable":
		return waitAfterSpec{mode: waitAfterDOMStable}, nil
	case v == "network-idle":
		return waitAfterSpec{mode: waitAfterNetworkIdle}, nil
	case strings.HasPrefix(v, "selector:"):
		arg := strings.TrimSpace(strings.TrimPrefix(v, "selector:"))
		if arg == "" {
			return waitAfterSpec{}, fmt.Errorf("selector が空です。例: --wait-after selector:#result")
		}
		return waitAfterSpec{mode: waitAfterSelector, arg: arg}, nil
	case strings.HasPrefix(v, "xpath:"):
		arg := strings.TrimSpace(strings.TrimPrefix(v, "xpath:"))
		if arg == "" {
			return waitAfterSpec{}, fmt.Errorf("xpath が空です。例: --wait-after xpath://main")
		}
		return waitAfterSpec{mode: waitAfterXPath, arg: arg}, nil
	case strings.HasPrefix(v, "text-change:"):
		arg := strings.TrimSpace(strings.TrimPrefix(v, "text-change:"))
		if arg == "" {
			return waitAfterSpec{}, fmt.Errorf("text-change が空です。例: --wait-after text-change:完了")
		}
		return waitAfterSpec{mode: waitAfterTextChange, arg: arg}, nil
	default:
		return waitAfterSpec{}, fmt.Errorf("不明な --wait-after モードです: %s", v)
	}
}

func capturePostClickSnapshot(ctx context.Context) (postClickSnapshot, error) {
	var snap postClickSnapshot
	js := `(function() {
		const text = document.body ? (document.body.innerText || "") : "";
		return {bodyTextLen: text.length, title: document.title || "", url: location.href || ""};
	})()`
	if err := chromedp.Run(ctx, chromedp.Evaluate(js, &snap)); err != nil {
		return postClickSnapshot{}, err
	}
	return snap, nil
}

func waitAfterClick(ctx context.Context, spec waitAfterSpec, timeout, poll time.Duration, before postClickSnapshot) error {
	return waitAfterClickWithTracker(ctx, spec, timeout, poll, before, nil)
}

func waitAfterClickWithTracker(ctx context.Context, spec waitAfterSpec, timeout, poll time.Duration, before postClickSnapshot, tracker *networkIdleTracker) error {
	if spec.mode == waitAfterNone {
		return nil
	}
	if timeout <= 0 {
		timeout = 5 * time.Second
	}
	if poll <= 0 {
		poll = 250 * time.Millisecond
	}

	deadline := time.Now().Add(timeout)
	stableWindow := 1200 * time.Millisecond
	if spec.mode == waitAfterNetworkIdle {
		stableWindow = 800 * time.Millisecond
	}

	var lastFingerprint string
	lastChange := time.Now()

	for time.Now().Before(deadline) {
		ready, fingerprint, err := waitConditionState(ctx, spec, before, tracker)
		if err != nil {
			return err
		}

		if fingerprint != lastFingerprint {
			lastFingerprint = fingerprint
			lastChange = time.Now()
		}

		switch spec.mode {
		case waitAfterDOMStable, waitAfterNetworkIdle:
			if ready && time.Since(lastChange) >= stableWindow {
				return nil
			}
		default:
			if ready {
				return nil
			}
		}

		time.Sleep(poll)
	}

	return waitAfterTimeoutError{mode: modeLabel(spec)}
}

func modeLabel(spec waitAfterSpec) string {
	switch spec.mode {
	case waitAfterDOMStable:
		return "dom-stable"
	case waitAfterSelector:
		return "selector"
	case waitAfterXPath:
		return "xpath"
	case waitAfterTextChange:
		return "text-change"
	case waitAfterNetworkIdle:
		return "network-idle"
	default:
		return "none"
	}
}

func waitConditionState(ctx context.Context, spec waitAfterSpec, before postClickSnapshot, tracker *networkIdleTracker) (bool, string, error) {
	switch spec.mode {
	case waitAfterDOMStable:
		var s struct {
			ReadyState string `json:"readyState"`
			URL        string `json:"url"`
			Nodes      int    `json:"nodes"`
			TextLen    int    `json:"textLen"`
		}
		js := `(function() {
			return {
				readyState: document.readyState || "",
				url: location.href || "",
				nodes: document.getElementsByTagName("*").length,
				textLen: document.body ? (document.body.innerText || "").length : 0
			};
		})()`
		if err := chromedp.Run(ctx, chromedp.Evaluate(js, &s)); err != nil {
			return false, "", err
		}
		ready := s.ReadyState == "interactive" || s.ReadyState == "complete"
		fp := fmt.Sprintf("%s|%s|%d|%d", s.ReadyState, s.URL, s.Nodes, s.TextLen)
		return ready, fp, nil

	case waitAfterNetworkIdle:
		if tracker == nil {
			return false, "", fmt.Errorf("network-idle tracker is required")
		}
		var s struct {
			ReadyState string `json:"readyState"`
			URL        string `json:"url"`
		}
		js := `(function() {
			return {
				readyState: document.readyState || "",
				url: location.href || ""
			};
		})()`
		if err := chromedp.Run(ctx, chromedp.Evaluate(js, &s)); err != nil {
			return false, "", err
		}
		readyStateReady := s.ReadyState == "interactive" || s.ReadyState == "complete"
		inflight := tracker.Inflight()
		ready := readyStateReady && inflight <= 0
		fp := fmt.Sprintf("%s|%s|inflight=%d", s.ReadyState, s.URL, inflight)
		return ready, fp, nil

	case waitAfterSelector:
		var ok bool
		js := fmt.Sprintf(`(function() {
			const el = document.querySelector(%q);
			if (!el) return false;
			const style = getComputedStyle(el);
			if (style.display === "none" || style.visibility === "hidden") return false;
			const r = el.getBoundingClientRect();
			return r.width > 0 && r.height > 0;
		})()`, spec.arg)
		if err := chromedp.Run(ctx, chromedp.Evaluate(js, &ok)); err != nil {
			return false, "", err
		}
		return ok, fmt.Sprintf("selector:%s:%t", spec.arg, ok), nil

	case waitAfterXPath:
		var ok bool
		js := fmt.Sprintf(`(function() {
			const x = %q;
			const el = document.evaluate(x, document, null, XPathResult.FIRST_ORDERED_NODE_TYPE, null).singleNodeValue;
			if (!el) return false;
			const style = getComputedStyle(el);
			if (style.display === "none" || style.visibility === "hidden") return false;
			const r = el.getBoundingClientRect();
			return r.width > 0 && r.height > 0;
		})()`, spec.arg)
		if err := chromedp.Run(ctx, chromedp.Evaluate(js, &ok)); err != nil {
			return false, "", err
		}
		return ok, fmt.Sprintf("xpath:%s:%t", spec.arg, ok), nil

	case waitAfterTextChange:
		var s struct {
			Contains bool   `json:"contains"`
			TextLen  int    `json:"textLen"`
			Title    string `json:"title"`
			URL      string `json:"url"`
		}
		js := fmt.Sprintf(`(function() {
			const text = document.body ? (document.body.innerText || "") : "";
			return {
				contains: text.includes(%q),
				textLen: text.length,
				title: document.title || "",
				url: location.href || ""
			};
		})()`, spec.arg)
		if err := chromedp.Run(ctx, chromedp.Evaluate(js, &s)); err != nil {
			return false, "", err
		}
		changed := s.TextLen != before.bodyTextLen || s.Title != before.title || s.URL != before.url
		return s.Contains && changed, fmt.Sprintf("text:%t|len:%d|title:%s|url:%s", s.Contains, s.TextLen, s.Title, s.URL), nil
	}
	return false, "none", nil
}

type networkIdleTracker struct {
	mu      sync.Mutex
	active  bool
	tracked map[network.RequestID]struct{}
}

func newNetworkIdleTracker(ctx context.Context) (*networkIdleTracker, error) {
	t := &networkIdleTracker{
		tracked: make(map[network.RequestID]struct{}),
	}

	if err := chromedp.Run(ctx, network.Enable()); err != nil {
		return nil, fmt.Errorf("Network.enable に失敗しました: %w", err)
	}

	chromedp.ListenTarget(ctx, func(ev interface{}) {
		switch e := ev.(type) {
		case *network.EventRequestWillBeSent:
			t.onRequestStart(e)
		case *network.EventLoadingFinished:
			t.onRequestDone(e.RequestID)
		case *network.EventLoadingFailed:
			t.onRequestDone(e.RequestID)
		}
	})
	return t, nil
}

func (t *networkIdleTracker) Start() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.active = true
}

func (t *networkIdleTracker) Stop() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.active = false
	clear(t.tracked)
}

func (t *networkIdleTracker) Inflight() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return len(t.tracked)
}

func (t *networkIdleTracker) onRequestStart(e *network.EventRequestWillBeSent) {
	if e == nil {
		return
	}
	if !isTrackedResourceType(e.Type) {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if !t.active {
		return
	}
	t.tracked[e.RequestID] = struct{}{}
}

func (t *networkIdleTracker) onRequestDone(id network.RequestID) {
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.tracked, id)
}

func isTrackedResourceType(rt network.ResourceType) bool {
	switch rt {
	case network.ResourceTypeXHR,
		network.ResourceTypeFetch,
		network.ResourceTypeDocument,
		network.ResourceTypeScript:
		return true
	default:
		return false
	}
}
