package cmd

import (
	"context"
	"strings"
	"testing"

	"github.com/takutechno/kuroko-webdriver/pkg/browser"
)

func TestFilterReadNodesCompact(t *testing.T) {
	nodes := []readNode{
		{
			ID:                 1,
			Depth:              2,
			Tag:                "button",
			Text:               "Search",
			XPath:              "//button[@id='submit']",
			Interactive:        true,
			DirectlyActionable: true,
			Attributes: map[string]string{
				"aria-label": "Search",
				"title":      "",
			},
			Rect: &readNodeRect{Width: 100, Height: 40},
		},
	}

	got := filterReadNodes(nodes, true, 2, true)
	if len(got) != 1 {
		t.Fatalf("expected 1 node, got %d", len(got))
	}
	if got[0].ID != 0 {
		t.Fatalf("expected compact mode to drop id, got %d", got[0].ID)
	}
	if got[0].Rect != nil {
		t.Fatalf("expected compact mode to drop rect")
	}
	if _, ok := got[0].Attributes["title"]; ok {
		t.Fatalf("expected empty attributes to be dropped")
	}
	if got[0].Attributes["aria-label"] != "Search" {
		t.Fatalf("expected non-empty attribute to remain")
	}
}

func TestResolveXPathByRef(t *testing.T) {
	origTargetID := currentTargetIDFunc
	origLoad := loadSnapshotStateFunc
	origClear := clearSnapshotStateFunc
	origIdentity := currentPageIdentityFunc
	defer func() {
		currentTargetIDFunc = origTargetID
		loadSnapshotStateFunc = origLoad
		clearSnapshotStateFunc = origClear
		currentPageIdentityFunc = origIdentity
	}()

	currentTargetIDFunc = func() (string, error) {
		return "tab-1", nil
	}
	loadSnapshotStateFunc = func(targetID string) (browser.SnapshotState, error) {
		return browser.SnapshotState{
			SnapshotID:       "snap-1",
			URL:              "https://example.com",
			Title:            "Example",
			BodyTextLength:   120,
			InteractiveCount: 3,
			Refs: map[string]string{
				"@rabc-1": "//button[@id='submit']",
			},
		}, nil
	}
	clearCalled := false
	clearSnapshotStateFunc = func(targetID string) error {
		clearCalled = true
		return nil
	}
	currentPageIdentityFunc = func(ctx context.Context) (pageIdentity, error) {
		return pageIdentity{
			URL:              "https://example.com",
			Title:            "Example",
			BodyTextLength:   120,
			InteractiveCount: 3,
		}, nil
	}

	got, err := resolveXPathByRef(context.Background(), "@rabc-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "//button[@id='submit']" {
		t.Fatalf("unexpected xpath: %q", got)
	}
	if clearCalled {
		t.Fatalf("snapshot state should not be cleared on valid ref")
	}
}

func TestResolveXPathByRefRejectsStaleSnapshot(t *testing.T) {
	origTargetID := currentTargetIDFunc
	origLoad := loadSnapshotStateFunc
	origClear := clearSnapshotStateFunc
	origIdentity := currentPageIdentityFunc
	defer func() {
		currentTargetIDFunc = origTargetID
		loadSnapshotStateFunc = origLoad
		clearSnapshotStateFunc = origClear
		currentPageIdentityFunc = origIdentity
	}()

	currentTargetIDFunc = func() (string, error) {
		return "tab-1", nil
	}
	loadSnapshotStateFunc = func(targetID string) (browser.SnapshotState, error) {
		return browser.SnapshotState{
			URL:              "https://example.com",
			Title:            "Example",
			BodyTextLength:   120,
			InteractiveCount: 3,
			Refs:             map[string]string{"@rabc-1": "//button[@id='submit']"},
		}, nil
	}
	clearCalled := false
	clearSnapshotStateFunc = func(targetID string) error {
		clearCalled = true
		return nil
	}
	currentPageIdentityFunc = func(ctx context.Context) (pageIdentity, error) {
		return pageIdentity{
			URL:              "https://example.com/changed",
			Title:            "Changed",
			BodyTextLength:   121,
			InteractiveCount: 4,
		}, nil
	}

	_, err := resolveXPathByRef(context.Background(), "@rabc-1")
	if err == nil {
		t.Fatal("expected stale ref error")
	}
	if !strings.Contains(err.Error(), "古くなっています") {
		t.Fatalf("unexpected error: %v", err)
	}
	if !clearCalled {
		t.Fatal("expected stale snapshot to be cleared")
	}
}
