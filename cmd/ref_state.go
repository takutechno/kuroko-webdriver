package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/takutechno/kuroko-webdriver/pkg/browser"
	"github.com/takutechno/kuroko-webdriver/pkg/vision"

	"github.com/chromedp/chromedp"
)

type readNodeRect struct {
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
}

type readNode struct {
	ID                 int               `json:"id,omitempty"`
	Ref                string            `json:"ref,omitempty"`
	Depth              int               `json:"depth,omitempty"`
	Tag                string            `json:"tag"`
	Text               string            `json:"text"`
	XPath              string            `json:"xpath"`
	FramePath          []string          `json:"frame_path,omitempty"`
	ShadowHostPath     []string          `json:"shadow_host_path,omitempty"`
	DirectlyActionable bool              `json:"directly_actionable"`
	Interactive        bool              `json:"interactive"`
	Attributes         map[string]string `json:"attributes,omitempty"`
	Rect               *readNodeRect     `json:"rect,omitempty"`
}

type readSnapshotOutput struct {
	SnapshotID string     `json:"snapshot_id"`
	NodeCount  int        `json:"node_count"`
	Nodes      []readNode `json:"nodes"`
}

type pageIdentity struct {
	URL              string `json:"url"`
	Title            string `json:"title"`
	BodyTextLength   int    `json:"body_text_length"`
	InteractiveCount int    `json:"interactive_count"`
}

func extractCurrentPageIdentity(ctx context.Context) (pageIdentity, error) {
	var raw string
	if err := chromedp.Run(ctx, vision.ExtractPageIdentity(&raw)); err != nil {
		return pageIdentity{}, err
	}
	var identity pageIdentity
	if err := json.Unmarshal([]byte(raw), &identity); err != nil {
		return pageIdentity{}, err
	}
	return identity, nil
}

func buildSnapshotID() string {
	return fmt.Sprintf("%x", time.Now().UnixNano())
}

func assignSnapshotRefs(nodes []readNode, snapshotID string) map[string]string {
	shortID := snapshotID
	if len(shortID) > 10 {
		shortID = shortID[:10]
	}
	refs := make(map[string]string, len(nodes))
	for i := range nodes {
		ref := fmt.Sprintf("@r%s-%d", shortID, i+1)
		nodes[i].Ref = ref
		refs[ref] = nodes[i].XPath
	}
	return refs
}

func filterReadNodes(nodes []readNode, interactiveOnly bool, maxDepth int, compact bool) []readNode {
	filtered := make([]readNode, 0, len(nodes))
	for _, node := range nodes {
		if interactiveOnly && !node.Interactive {
			continue
		}
		if maxDepth > 0 && node.Depth > maxDepth {
			continue
		}
		node.Depth = 0
		if compact {
			node.ID = 0
			node.FramePath = nil
			node.ShadowHostPath = nil
			node.Rect = nil
			node.DirectlyActionable = false
			node.Attributes = compactAttributes(node.Attributes)
		}
		filtered = append(filtered, node)
	}
	return filtered
}

func compactAttributes(attrs map[string]string) map[string]string {
	if len(attrs) == 0 {
		return nil
	}
	out := make(map[string]string)
	for key, value := range attrs {
		if strings.TrimSpace(value) == "" {
			continue
		}
		out[key] = value
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func snapshotMatchesIdentity(state browser.SnapshotState, identity pageIdentity) bool {
	return state.URL == identity.URL &&
		state.Title == identity.Title &&
		state.BodyTextLength == identity.BodyTextLength &&
		state.InteractiveCount == identity.InteractiveCount
}
