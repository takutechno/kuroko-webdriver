package browser_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/takutechno/kuroko-webdriver/pkg/browser"
)

func TestNewRemoteContext_Signature(t *testing.T) {
	// This test mainly verifies that the function signature exists and returns the expected types.
	// Since we don't have a running Chrome, we expect it might timeout or return a context that fails later.
	// For NewRemoteAllocator, it doesn't actually connect until an action is triggered,
	// so it should return a valid context immediately.

	ctx, cancel := browser.NewRemoteContext("ws://127.0.0.1:9222")
	defer cancel()

	if ctx == nil {
		t.Fatal("Expected context to be non-nil")
	}

	// Verify that the context has a deadline or can be cancelled
	select {
	case <-ctx.Done():
		t.Fatal("Context should not be done yet")
	default:
		// OK
	}
}

func TestNewRemoteContext_WithTimeout(t *testing.T) {
	// Verify we can wrap it with a timeout
	ctx, cancel := browser.NewRemoteContext("ws://127.0.0.1:9222")
	defer cancel()

	ctx, cancelTimeout := context.WithTimeout(ctx, 1*time.Millisecond)
	defer cancelTimeout()

	<-ctx.Done()
	if ctx.Err() != context.DeadlineExceeded {
		t.Errorf("Expected DeadlineExceeded, got %v", ctx.Err())
	}
}

func newTestServer(t *testing.T, targets []browser.Target) *httptest.Server {
	t.Helper()

	targetJSON, err := json.Marshal(targets)
	if err != nil {
		t.Fatalf("failed to marshal targets: %v", err)
	}
	versionJSON := []byte(`{"webSocketDebuggerUrl":"ws://127.0.0.1:9222/devtools/browser/test"}`)

	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/json":
			w.Header().Set("Content-Type", "application/json")
			w.Write(targetJSON)
		case "/json/version":
			w.Header().Set("Content-Type", "application/json")
			w.Write(versionJSON)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
}

// TestGetFirstPageTarget_Success tests successful retrieval of page target
func TestGetFirstPageTarget_Success(t *testing.T) {
	// Create a mock HTTP server
	targets := []browser.Target{
		{ID: "tab1", Type: "page", Title: "Test Page", URL: "https://example.com", WebSocketDebuggerURL: "ws://127.0.0.1:9222/devtools/page/tab1"},
	}
	server := newTestServer(t, targets)
	defer server.Close()

	// Extract host from server URL (remove http://)
	host := strings.TrimPrefix(server.URL, "http://")

	target, err := browser.GetFirstPageTarget(host)
	if err != nil {
		t.Fatalf("GetFirstPageTarget failed: %v", err)
	}

	if target.ID != "tab1" {
		t.Errorf("Expected target ID 'tab1', got '%s'", target.ID)
	}
	if target.Type != "page" {
		t.Errorf("Expected target Type 'page', got '%s'", target.Type)
	}
}

// TestGetFirstPageTarget_NoPageTarget tests error when no page target exists
func TestGetFirstPageTarget_NoPageTarget(t *testing.T) {
	// Create a mock HTTP server with no page targets
	targets := []browser.Target{
		{ID: "bg1", Type: "background_page", Title: "Extension", URL: "chrome-extension://abc"},
	}
	server := newTestServer(t, targets)
	defer server.Close()

	host := strings.TrimPrefix(server.URL, "http://")

	_, err := browser.GetFirstPageTarget(host)
	if err == nil {
		t.Fatal("Expected error when no page target exists")
	}
	if !strings.Contains(err.Error(), "no page target found") {
		t.Errorf("Expected 'no page target found' error, got: %v", err)
	}
}

// TestGetFirstPageTarget_ConnectionError tests error handling for connection failures
func TestGetFirstPageTarget_ConnectionError(t *testing.T) {
	// Use a non-existent host
	_, err := browser.GetFirstPageTarget("127.0.0.1:59999")
	if err == nil {
		t.Fatal("Expected error for connection failure")
	}
}

// TestListTabs_Success tests listing all page tabs
func TestListTabs_Success(t *testing.T) {
	targets := []browser.Target{
		{ID: "tab1", Type: "page", Title: "Page 1", URL: "https://example.com"},
		{ID: "tab2", Type: "page", Title: "Page 2", URL: "https://example.org"},
		{ID: "bg1", Type: "background_page", Title: "Extension", URL: "chrome-extension://abc"},
	}
	server := newTestServer(t, targets)
	defer server.Close()

	host := strings.TrimPrefix(server.URL, "http://")

	tabs, err := browser.ListTabs(host)
	if err != nil {
		t.Fatalf("ListTabs failed: %v", err)
	}

	// Should only return page targets
	if len(tabs) != 2 {
		t.Errorf("Expected 2 tabs, got %d", len(tabs))
	}
}

// TestGetTargetByID_Success tests getting a specific target by ID
func TestGetTargetByID_Success(t *testing.T) {
	targets := []browser.Target{
		{ID: "tab1", Type: "page", Title: "Page 1", URL: "https://example.com", WebSocketDebuggerURL: "ws://127.0.0.1:9222/devtools/page/tab1"},
		{ID: "tab2", Type: "page", Title: "Page 2", URL: "https://example.org", WebSocketDebuggerURL: "ws://127.0.0.1:9222/devtools/page/tab2"},
	}
	server := newTestServer(t, targets)
	defer server.Close()

	host := strings.TrimPrefix(server.URL, "http://")

	target, err := browser.GetTargetByID(host, "tab2")
	if err != nil {
		t.Fatalf("GetTargetByID failed: %v", err)
	}

	if target.ID != "tab2" {
		t.Errorf("Expected target ID 'tab2', got '%s'", target.ID)
	}
	if target.Title != "Page 2" {
		t.Errorf("Expected title 'Page 2', got '%s'", target.Title)
	}
}

// TestGetTargetByID_NotFound tests error when target ID doesn't exist
func TestGetTargetByID_NotFound(t *testing.T) {
	targets := []browser.Target{
		{ID: "tab1", Type: "page", Title: "Page 1", URL: "https://example.com"},
	}
	server := newTestServer(t, targets)
	defer server.Close()

	host := strings.TrimPrefix(server.URL, "http://")

	_, err := browser.GetTargetByID(host, "nonexistent")
	if err == nil {
		t.Fatal("Expected error when target ID doesn't exist")
	}
	if !strings.Contains(err.Error(), "not found") {
		t.Errorf("Expected 'not found' error, got: %v", err)
	}
}

func TestAttachToFirstTab_Success(t *testing.T) {
	targets := []browser.Target{
		{ID: "tab1", Type: "page", Title: "Page 1", URL: "https://example.com"},
	}
	server := newTestServer(t, targets)
	defer server.Close()

	host := strings.TrimPrefix(server.URL, "http://")

	ctx, cancel, err := browser.AttachToFirstTab(host)
	if err != nil {
		t.Fatalf("AttachToFirstTab failed: %v", err)
	}
	if ctx == nil || cancel == nil {
		t.Fatal("Expected non-nil context and cancel")
	}
	cancel()
}

func TestAttachToTab_Success(t *testing.T) {
	targets := []browser.Target{
		{ID: "tab1", Type: "page", Title: "Page 1", URL: "https://example.com"},
		{ID: "tab2", Type: "page", Title: "Page 2", URL: "https://example.org"},
	}
	server := newTestServer(t, targets)
	defer server.Close()

	host := strings.TrimPrefix(server.URL, "http://")

	ctx, cancel, err := browser.AttachToTab(host, "tab2")
	if err != nil {
		t.Fatalf("AttachToTab failed: %v", err)
	}
	if ctx == nil || cancel == nil {
		t.Fatal("Expected non-nil context and cancel")
	}
	cancel()
}

func TestAttachToTab_NotFound(t *testing.T) {
	targets := []browser.Target{
		{ID: "tab1", Type: "page", Title: "Page 1", URL: "https://example.com"},
	}
	server := newTestServer(t, targets)
	defer server.Close()

	host := strings.TrimPrefix(server.URL, "http://")

	_, _, err := browser.AttachToTab(host, "missing")
	if err == nil {
		t.Fatal("Expected error for missing tab ID")
	}
}

func TestAttachToTabByIndex_Success(t *testing.T) {
	targets := []browser.Target{
		{ID: "tab1", Type: "page", Title: "Page 1", URL: "https://example.com"},
		{ID: "tab2", Type: "page", Title: "Page 2", URL: "https://example.org"},
	}
	server := newTestServer(t, targets)
	defer server.Close()

	host := strings.TrimPrefix(server.URL, "http://")

	ctx, cancel, err := browser.AttachToTabByIndex(host, 1, false)
	if err != nil {
		t.Fatalf("AttachToTabByIndex failed: %v", err)
	}
	if ctx == nil || cancel == nil {
		t.Fatal("Expected non-nil context and cancel")
	}
	cancel()
}

func TestAttachToTabByIndex_OutOfRange(t *testing.T) {
	targets := []browser.Target{
		{ID: "tab1", Type: "page", Title: "Page 1", URL: "https://example.com"},
	}
	server := newTestServer(t, targets)
	defer server.Close()

	host := strings.TrimPrefix(server.URL, "http://")

	_, _, err := browser.AttachToTabByIndex(host, 2, false)
	if err == nil {
		t.Fatal("Expected error for out-of-range index")
	}
	var tabErr *browser.TabSelectionError
	if !errors.As(err, &tabErr) {
		t.Fatalf("expected TabSelectionError, got %T", err)
	}
}

func TestAttachToTabByIndexWithFallback_FallsBackToFirstTab(t *testing.T) {
	targets := []browser.Target{
		{ID: "tab1", Type: "page", Title: "Page 1", URL: "https://example.com"},
		{ID: "tab2", Type: "page", Title: "Page 2", URL: "https://example.org"},
	}
	server := newTestServer(t, targets)
	defer server.Close()

	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)

	host := strings.TrimPrefix(server.URL, "http://")

	_, cancel, err := browser.AttachToTabByIndexWithFallback(host, 9, false, true)
	if err != nil {
		t.Fatalf("AttachToTabByIndexWithFallback failed: %v", err)
	}
	cancel()

	lastTabPath := filepath.Join(tmpHome, "Library/Application Support/kuroko-webdriver/last_tab_id")
	got, err := os.ReadFile(lastTabPath)
	if err != nil {
		t.Fatalf("failed to read last tab state: %v", err)
	}
	if strings.TrimSpace(string(got)) != "tab1" {
		t.Fatalf("expected fallback to select first tab, got %q", strings.TrimSpace(string(got)))
	}
}

func TestAttachToTabByIndex_ExplicitZeroIgnoresLastUsed(t *testing.T) {
	targets := []browser.Target{
		{ID: "tab1", Type: "page", Title: "Page 1", URL: "https://example.com"},
		{ID: "tab2", Type: "page", Title: "Page 2", URL: "https://example.org"},
	}
	server := newTestServer(t, targets)
	defer server.Close()

	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)
	lastTabPath := filepath.Join(tmpHome, "Library/Application Support/kuroko-webdriver/last_tab_id")
	if err := os.MkdirAll(filepath.Dir(lastTabPath), 0o755); err != nil {
		t.Fatalf("failed to create temp state dir: %v", err)
	}
	if err := os.WriteFile(lastTabPath, []byte("tab2"), 0o600); err != nil {
		t.Fatalf("failed to seed last tab state: %v", err)
	}

	host := strings.TrimPrefix(server.URL, "http://")

	_, cancel, err := browser.AttachToTabByIndex(host, 0, false)
	if err != nil {
		t.Fatalf("AttachToTabByIndex failed: %v", err)
	}
	cancel()

	got, err := os.ReadFile(lastTabPath)
	if err != nil {
		t.Fatalf("failed to read last tab state: %v", err)
	}
	if strings.TrimSpace(string(got)) != "tab1" {
		t.Fatalf("expected explicit index 0 to select first tab, got %q", strings.TrimSpace(string(got)))
	}
}

func TestAttachToTabByIndex_DefaultPrefersLastUsed(t *testing.T) {
	targets := []browser.Target{
		{ID: "tab1", Type: "page", Title: "Page 1", URL: "https://example.com"},
		{ID: "tab2", Type: "page", Title: "Page 2", URL: "https://example.org"},
	}
	server := newTestServer(t, targets)
	defer server.Close()

	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)
	lastTabPath := filepath.Join(tmpHome, "Library/Application Support/kuroko-webdriver/last_tab_id")
	if err := os.MkdirAll(filepath.Dir(lastTabPath), 0o755); err != nil {
		t.Fatalf("failed to create temp state dir: %v", err)
	}
	if err := os.WriteFile(lastTabPath, []byte("tab2"), 0o600); err != nil {
		t.Fatalf("failed to seed last tab state: %v", err)
	}

	host := strings.TrimPrefix(server.URL, "http://")

	_, cancel, err := browser.AttachToTabByIndex(host, 0, true)
	if err != nil {
		t.Fatalf("AttachToTabByIndex failed: %v", err)
	}
	cancel()

	got, err := os.ReadFile(lastTabPath)
	if err != nil {
		t.Fatalf("failed to read last tab state: %v", err)
	}
	if strings.TrimSpace(string(got)) != "tab2" {
		t.Fatalf("expected omitted tab selection to preserve last-used tab, got %q", strings.TrimSpace(string(got)))
	}
}
