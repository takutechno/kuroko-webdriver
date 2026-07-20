package cmd

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestWaitForDevToolsReady_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/json/version" {
			_, _ = w.Write([]byte(`{"webSocketDebuggerUrl":"ws://127.0.0.1:9222/devtools/browser/test"}`))
			return
		}
		if r.URL.Path == "/json" {
			_, _ = w.Write([]byte(`[]`))
			return
		}
		if r.URL.Path != "/json/version" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
	}))
	defer server.Close()

	host := strings.TrimPrefix(server.URL, "http://")
	if err := waitForDevToolsReady(host, 2*time.Second, 50*time.Millisecond); err != nil {
		t.Fatalf("expected ready check to succeed: %v", err)
	}
}

func TestWaitForDevToolsReady_Timeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/json/version" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = w.Write([]byte(`{"status":"not-ready"}`))
	}))
	defer server.Close()

	host := strings.TrimPrefix(server.URL, "http://")
	if err := waitForDevToolsReady(host, 150*time.Millisecond, 50*time.Millisecond); err == nil {
		t.Fatal("expected timeout error")
	}
}
