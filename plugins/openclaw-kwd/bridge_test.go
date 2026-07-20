package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestMCPToolsListHidesActionsByDefault(t *testing.T) {
	resp := handleMCPRequest(mcpRequest{JSONRPC: "2.0", ID: json.RawMessage(`1`), Method: "tools/list"}, defaultBridgeConfig(), fakeRunner{})
	result := resp.Result.(map[string]any)
	tools := result["tools"].([]map[string]any)
	for _, tool := range tools {
		if tool["name"] == "click" || tool["name"] == "type" {
			t.Fatalf("mutating MCP tool %q should not be listed by default", tool["name"])
		}
	}
}

func TestMCPToolsCallUsesBridgePolicy(t *testing.T) {
	resp := handleMCPRequest(mcpRequest{
		JSONRPC: "2.0",
		ID:      json.RawMessage(`1`),
		Method:  "tools/call",
		Params:  json.RawMessage(`{"name":"goto","arguments":{"url":"data:text/html,blocked"}}`),
	}, defaultBridgeConfig(), &recordingRunner{})
	result := resp.Result.(map[string]any)
	if result["isError"] != true {
		t.Fatalf("expected disallowed URL to become MCP tool error: %#v", result)
	}
}

func TestServeMCPRespondsToInitialize(t *testing.T) {
	var out bytes.Buffer
	if err := serveMCP(bytes.NewBufferString("{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"initialize\"}\n"), &out, defaultBridgeConfig(), fakeRunner{}); err != nil {
		t.Fatalf("serve MCP: %v", err)
	}
	var response mcpResponse
	if err := json.Unmarshal(out.Bytes(), &response); err != nil {
		t.Fatalf("parse MCP response: %v", err)
	}
	result := response.Result.(map[string]any)
	if result["protocolVersion"] != mcpProtocolVersion {
		t.Fatalf("unexpected protocol version: %#v", result)
	}
}

type fakeRunner struct {
	results map[string]commandResult
}

func (f fakeRunner) Run(_ context.Context, args []string) (commandResult, error) {
	key := strings.Join(args, "\x00")
	if res, ok := f.results[key]; ok {
		return res, nil
	}
	return commandResult{
		ExitCode: 1,
		Stderr:   "unexpected args: " + strings.Join(args, " "),
	}, nil
}

type recordingRunner struct {
	calls [][]string
}

func (r *recordingRunner) Run(_ context.Context, args []string) (commandResult, error) {
	r.calls = append(r.calls, append([]string{}, args...))
	return commandResult{}, nil
}

func TestDescribePluginIncludesRequiredTools(t *testing.T) {
	manifest := describePlugin(defaultBridgeConfig())
	required := []string{"search", "ensure_tab", "new_tab", "reset_to_blank", "search_results", "goto", "read_summary", "read_xpath", "extract_xpath", "capture_xpath", "click", "type"}
	for _, name := range required {
		found := false
		for _, tool := range manifest.Tools {
			if tool.Name == name {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("tool %q not found in manifest", name)
		}
	}
}

func TestHandleCallEnsureTabReturnsRecoverableError(t *testing.T) {
	cfg := defaultBridgeConfig()
	runner := fakeRunner{
		results: map[string]commandResult{
			strings.Join([]string{"tab", "list"}, "\x00"): {
				Stdout: `{"tabs":[{"index":0,"id":"tab0","title":"Tab 0","url":"https://example.com"}]}`,
			},
		},
	}

	resp := handleCall(context.Background(), cfg, runner, callRequest{
		Tool:  "ensure_tab",
		Input: mustMarshalRaw(ensureTabInput{Tab: intPtr(3)}),
	})
	if resp.OK {
		t.Fatalf("expected recoverable error")
	}
	if resp.Error == nil || resp.Error.Code != "tab_not_found" || !resp.Error.Recoverable {
		t.Fatalf("unexpected error: %+v", resp.Error)
	}
	if len(resp.Error.AvailableTabs) != 1 {
		t.Fatalf("expected available tabs to be returned, got %+v", resp.Error.AvailableTabs)
	}
}

func TestHandleCallSearchFallsBackToFirstTabWhenRequested(t *testing.T) {
	cfg := defaultBridgeConfig()
	runner := fakeRunner{
		results: map[string]commandResult{
			strings.Join([]string{"tab", "list"}, "\x00"): {
				Stdout: `{"tabs":[{"index":0,"id":"tab0","title":"Tab 0","url":"https://example.com"}]}`,
			},
			strings.Join([]string{"search", "OpenAI latest", "--engine", "google", "--news", "--tab", "0"}, "\x00"): {
				Stdout: "OK",
			},
			strings.Join([]string{"read", "--summary", "--tab", "0"}, "\x00"): {
				Stdout: `{"url":"https://www.google.com/search?q=OpenAI+latest&tbm=nws","title":"OpenAI latest - Google Search","has_iframe":false,"iframe_count":0,"interactive_count":9,"page_type":"search","blocked":false,"main_candidates":[{"xpath":"//main","tag":"main","score":120,"reason":"tag=main"}]}`,
			},
			strings.Join([]string{"search-results", "--max-results", "10", "--tab", "0"}, "\x00"): {
				Stdout: `{"url":"https://www.google.com/search?q=OpenAI+latest&tbm=nws","title":"OpenAI latest - Google Search","engine":"google","query":"OpenAI latest","page_type":"search","blocked":false,"results":[]}`,
			},
		},
	}

	resp := handleCall(context.Background(), cfg, runner, callRequest{
		Tool:  "search",
		Input: mustMarshalRaw(searchInput{Query: "OpenAI latest", Engine: "google", News: true, Tab: intPtr(4), TabFallback: "first"}),
	})
	if !resp.OK {
		t.Fatalf("expected success, got %+v", resp.Error)
	}
	if len(resp.Warnings) == 0 {
		t.Fatalf("expected fallback warning")
	}
}

func intPtr(v int) *int {
	return &v
}

func TestHandleCallSearchAttachesStructuredResults(t *testing.T) {
	cfg := defaultBridgeConfig()
	runner := fakeRunner{
		results: map[string]commandResult{
			strings.Join([]string{"search", "OpenAI latest", "--engine", "google"}, "\x00"): {
				Stdout: "OK",
			},
			strings.Join([]string{"read", "--summary"}, "\x00"): {
				Stdout: `{"url":"https://www.google.com/search?q=OpenAI+latest","title":"OpenAI latest - Google Search","has_iframe":false,"iframe_count":0,"interactive_count":9,"page_type":"search","blocked":false,"main_candidates":[{"xpath":"//main","tag":"main","score":120,"reason":"tag=main"}]}`,
			},
			strings.Join([]string{"search-results", "--max-results", "10"}, "\x00"): {
				Stdout: `{"url":"https://www.google.com/search?q=OpenAI+latest","title":"OpenAI latest - Google Search","engine":"google","query":"OpenAI latest","page_type":"search","blocked":false,"results":[{"rank":1,"title":"OpenAI launches update","href":"https://example.com/openai-update","snippet":"Story snippet","source":"Example News","xpath":"//a[1]"}]}`,
			},
		},
	}

	req := callRequest{
		Tool:  "search",
		Input: mustMarshalRaw(searchInput{Query: "OpenAI latest", Engine: "google"}),
	}
	resp := handleCall(context.Background(), cfg, runner, req)
	if !resp.OK {
		t.Fatalf("expected success, got error: %+v", resp.Error)
	}
	data, ok := resp.Data.(map[string]any)
	if !ok {
		t.Fatalf("response data should be a map")
	}
	results, ok := data["search_results"].([]searchResultItem)
	if !ok {
		t.Fatalf("search_results should be attached: %#v", data["search_results"])
	}
	if len(results) != 1 || results[0].Href != "https://example.com/openai-update" {
		t.Fatalf("unexpected search results: %#v", results)
	}
}

func TestHandleCallReadXPathReturnsLinksAndSummary(t *testing.T) {
	cfg := defaultBridgeConfig()
	runner := fakeRunner{
		results: map[string]commandResult{
			strings.Join([]string{"read", "--xpath", "//main", "--compact", "--refs"}, "\x00"): {
				Stdout: `{"snapshot_id":"abc123","node_count":1,"nodes":[{"tag":"a","text":"OpenAI","xpath":"//a[@id='x']","ref":"@rabc123-1","interactive":true,"attributes":{"href":"https://example.com"}}]}`,
			},
			strings.Join([]string{"read", "--summary"}, "\x00"): {
				Stdout: `{"url":"https://example.com","title":"Example","has_iframe":false,"iframe_count":0,"interactive_count":1,"page_type":"article","blocked":false,"headline":"Example headline","published_at":"2026-03-21T10:00:00Z","text_preview":"Preview","main_candidates":[{"xpath":"//main","tag":"main","score":120,"reason":"tag=main"}]}`,
			},
		},
	}

	req := callRequest{
		Tool:  "read_xpath",
		Input: mustMarshalRaw(readXPathInput{XPath: "//main", Compact: true, Refs: true}),
	}
	resp := handleCall(context.Background(), cfg, runner, req)
	if !resp.OK {
		t.Fatalf("expected success, got error: %+v", resp.Error)
	}
	if resp.URL != "https://example.com" || resp.Title != "Example" {
		t.Fatalf("unexpected summary attachment: url=%q title=%q", resp.URL, resp.Title)
	}
	if data, ok := resp.Data.(map[string]any); ok {
		pageSummary, ok := data["page_summary"].(summaryPayload)
		if !ok || pageSummary.PageType != "article" || pageSummary.Headline != "Example headline" {
			t.Fatalf("unexpected page summary attachment: %#v", data["page_summary"])
		}
		if data["snapshot_id"] != "abc123" {
			t.Fatalf("expected snapshot_id to be attached, got %#v", data["snapshot_id"])
		}
	}
	if len(resp.LinkCandidates) != 1 {
		t.Fatalf("expected 1 link candidate, got %d", len(resp.LinkCandidates))
	}
	data, ok := resp.Data.(map[string]any)
	if !ok {
		t.Fatalf("response data should be a map")
	}
	if got := int(data["node_count"].(int)); got != 1 {
		t.Fatalf("expected node_count=1, got %d", got)
	}
}

func TestHandleCallClickParsesWaitTimeoutStatus(t *testing.T) {
	cfg := defaultBridgeConfig()
	cfg.AllowActions = true
	runner := fakeRunner{
		results: map[string]commandResult{
			strings.Join([]string{"click", "--label", "検索", "--first-match", "--wait-after", "dom-stable"}, "\x00"): {
				Stdout: "OK_WITH_WAIT_TIMEOUT | diff: no-observable-change",
			},
			strings.Join([]string{"read", "--summary"}, "\x00"): {
				Stdout: `{"url":"https://example.com/search","title":"Search","has_iframe":false,"iframe_count":0,"interactive_count":3,"page_type":"search","blocked":false,"main_candidates":[]}`,
			},
		},
	}

	req := callRequest{
		Tool:  "click",
		Input: mustMarshalRaw(clickInput{Label: "検索", FirstMatch: true, WaitAfter: "dom-stable"}),
	}
	resp := handleCall(context.Background(), cfg, runner, req)
	if !resp.OK {
		t.Fatalf("expected success, got %+v", resp.Error)
	}
	if resp.Status != statusOKWithWaitTimeout {
		t.Fatalf("expected status %q, got %q", statusOKWithWaitTimeout, resp.Status)
	}
	data := resp.Data.(map[string]any)
	if data["diff"] != "no-observable-change" {
		t.Fatalf("unexpected diff: %#v", data["diff"])
	}
}

func TestHandleCallDeniesMutatingTools(t *testing.T) {
	cfg := defaultBridgeConfig()
	cfg.AllowActions = false
	resp := handleCall(context.Background(), cfg, fakeRunner{}, callRequest{
		Tool:  "click",
		Input: mustMarshalRaw(clickInput{XPath: "//button"}),
	})
	if resp.OK {
		t.Fatalf("expected denial")
	}
	if resp.Status != statusDenied {
		t.Fatalf("expected denied status, got %q", resp.Status)
	}
	if resp.Error == nil || resp.Error.Code != "tool_denied" {
		t.Fatalf("unexpected error: %+v", resp.Error)
	}
}

func TestDefaultBridgeConfigDisablesActions(t *testing.T) {
	t.Setenv("KWD_OPENCLAW_ALLOW_ACTIONS", "")
	cfg := defaultBridgeConfig()
	click, ok := findToolDefinition("click")
	if !ok || toolAllowed(cfg, click) {
		t.Fatal("click should be denied by the default bridge configuration")
	}
	gotoTool, ok := findToolDefinition("goto")
	if !ok || !toolAllowed(cfg, gotoTool) {
		t.Fatal("read/navigation tools should remain available by default")
	}
}

func TestUnmarshalInputRejectsUnknownFields(t *testing.T) {
	var input captureXPathInput
	err := unmarshalInput(json.RawMessage(`{"xpath":"//main","output_path":"/tmp/out.png"}`), &input)
	if err == nil || !strings.Contains(err.Error(), "unknown field") {
		t.Fatalf("expected unknown field error, got %v", err)
	}
}

func TestValidateBridgeURL(t *testing.T) {
	for _, raw := range []string{"https://example.com", "http://example.com", "about:blank"} {
		if err := validateBridgeURL(raw); err != nil {
			t.Fatalf("expected %q to be allowed: %v", raw, err)
		}
	}
	for _, raw := range []string{"data:text/html,ok", "file:///tmp/private.html", "javascript:alert(1)", "chrome://settings", "https://"} {
		if err := validateBridgeURL(raw); err == nil {
			t.Fatalf("expected %q to be rejected", raw)
		}
	}
}

func TestHandleCallRejectsDisallowedURLBeforeInvokingKWD(t *testing.T) {
	runner := &recordingRunner{}
	resp := handleCall(context.Background(), defaultBridgeConfig(), runner, callRequest{
		Tool:  "goto",
		Input: json.RawMessage(`{"url":"data:text/html,ok"}`),
	})
	if resp.OK || resp.Status != statusInvalidRequest {
		t.Fatalf("expected invalid request, got %+v", resp)
	}
	if len(runner.calls) != 0 {
		t.Fatalf("expected no kwd invocation, got %+v", runner.calls)
	}
}

func TestCaptureXPathUsesBridgeManagedPaths(t *testing.T) {
	cfg := defaultBridgeConfig()
	cfg.CaptureDir = t.TempDir()
	cfg.DefaultMaxCaptures = 1
	runner := &recordingRunner{}

	def, ok := findToolDefinition("capture_xpath")
	if !ok {
		t.Fatal("capture_xpath definition not found")
	}
	resp := runCaptureXPath(context.Background(), cfg, runner, callRequest{Tool: "capture_xpath"}, def, captureXPathInput{
		XPath:       "//main",
		TaskID:      "task-1",
		MaxCaptures: 1,
	})
	if !resp.OK {
		t.Fatalf("expected success, got %+v", resp.Error)
	}
	if len(runner.calls) == 0 {
		t.Fatal("expected capture command arguments")
	}
	args := strings.Join(runner.calls[0], " ")
	if !strings.Contains(args, cfg.CaptureDir) || !strings.Contains(args, "capture-budget.json") {
		t.Fatalf("capture paths must be bridge-managed: %s", args)
	}
	data, ok := resp.Data.(map[string]any)
	if !ok {
		t.Fatalf("capture data should be a map: %#v", resp.Data)
	}
	if _, ok := data["output_path"]; ok {
		t.Fatalf("capture path must not be exposed by default: %#v", data)
	}
	info, err := os.Stat(cfg.CaptureDir)
	if err != nil {
		t.Fatalf("stat capture dir: %v", err)
	}
	if info.Mode().Perm() != 0o700 {
		t.Fatalf("capture dir mode = %o, want 0700", info.Mode().Perm())
	}
}

func TestBridgeResponseDoesNotExposeCommandConfigurationOrArguments(t *testing.T) {
	cfg := defaultBridgeConfig()
	cfg.KWDBin = "/private/kwd-test/bin/kwd"
	runner := fakeRunner{results: map[string]commandResult{
		strings.Join([]string{"read", "--summary"}, "\x00"): {
			Stdout: `{"url":"https://example.com","title":"Example","has_iframe":false,"iframe_count":0,"interactive_count":0,"blocked":false,"main_candidates":[]}`,
		},
	}}
	resp := handleCall(context.Background(), cfg, runner, callRequest{Tool: "read_summary", Input: json.RawMessage(`{}`)})
	body, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("marshal response: %v", err)
	}
	serialized := string(body)
	for _, forbidden := range []string{cfg.KWDBin, `"kwd_bin"`, `"kwd_args"`, `--summary`} {
		if strings.Contains(serialized, forbidden) {
			t.Fatalf("response exposes internal command detail %q: %s", forbidden, serialized)
		}
	}
}

func TestHandleCallReturnsStructuredTimeout(t *testing.T) {
	cfg := defaultBridgeConfig()
	runner := fakeRunner{
		results: map[string]commandResult{
			strings.Join([]string{"read", "--summary"}, "\x00"): {TimedOut: true},
		},
	}
	resp := handleCall(context.Background(), cfg, runner, callRequest{
		Tool:  "read_summary",
		Input: json.RawMessage(`{}`),
	})
	if resp.OK {
		t.Fatalf("expected timeout response")
	}
	if resp.Status != statusTimeout {
		t.Fatalf("expected timeout status, got %q", resp.Status)
	}
	if resp.Error == nil || resp.Error.Code != "kwd_timeout" {
		t.Fatalf("unexpected error: %+v", resp.Error)
	}
}
