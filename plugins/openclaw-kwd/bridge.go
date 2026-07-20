package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const (
	statusOK                = "ok"
	statusError             = "error"
	statusTimeout           = "timeout"
	statusDenied            = "denied"
	statusInvalidRequest    = "invalid_request"
	statusOKWithWaitTimeout = "ok_with_wait_timeout"
)

type callRequest struct {
	RequestID string          `json:"request_id,omitempty"`
	Tool      string          `json:"tool"`
	Input     json.RawMessage `json:"input"`
}

type toolResponse struct {
	RequestID      string          `json:"request_id,omitempty"`
	Tool           string          `json:"tool"`
	OK             bool            `json:"ok"`
	Status         string          `json:"status"`
	URL            string          `json:"url,omitempty"`
	Title          string          `json:"title,omitempty"`
	Data           any             `json:"data,omitempty"`
	LinkCandidates []linkCandidate `json:"link_candidates,omitempty"`
	Warnings       []string        `json:"warnings,omitempty"`
	Error          *responseError  `json:"error,omitempty"`
	Meta           responseMeta    `json:"meta"`
}

type responseMeta struct {
	Category      string   `json:"category"`
	Mutating      bool     `json:"mutating"`
	TimeoutMS     int      `json:"timeout_ms"`
	DurationMS    int64    `json:"duration_ms"`
	ResponseAtUTC string   `json:"response_at_utc"`
}

type responseError struct {
	Code          string    `json:"code"`
	Message       string    `json:"message"`
	Details       string    `json:"details,omitempty"`
	ExitCode      int       `json:"exit_code,omitempty"`
	Stderr        string    `json:"stderr,omitempty"`
	Recoverable   bool      `json:"recoverable,omitempty"`
	RequestedTab  *int      `json:"requested_tab,omitempty"`
	SuggestedTab  *int      `json:"suggested_tab,omitempty"`
	AvailableTabs []tabInfo `json:"available_tabs,omitempty"`
}

type commandResult struct {
	Stdout   string
	Stderr   string
	ExitCode int
	TimedOut bool
}

type kwdRunner interface {
	Run(context.Context, []string) (commandResult, error)
}

type execKWDRunner struct {
	bin string
}

type bridgeConfig struct {
	KWDBin             string
	CaptureDir         string
	ExposeCapturePath  bool
	AllowActions       bool
	AllowedTools       map[string]struct{}
	DeniedTools        map[string]struct{}
	SummaryTimeoutMS   int
	DefaultCaptureDPR  float64
	DefaultMaxBytes    int
	DefaultMaxCaptures int
}

type toolDefinition struct {
	Name             string `json:"name"`
	Description      string `json:"description"`
	Category         string `json:"category"`
	Mutating         bool   `json:"mutating"`
	DefaultTimeoutMS int    `json:"default_timeout_ms"`
	InputSchema      any    `json:"input_schema"`
}

type pluginManifest struct {
	Name          string           `json:"name"`
	Version       string           `json:"version"`
	Description   string           `json:"description"`
	Transport     string           `json:"transport"`
	EntryPoint    string           `json:"entry_point"`
	Tools         []toolDefinition `json:"tools"`
	Permissions   map[string]any   `json:"permissions"`
	Examples      []callRequest    `json:"examples"`
	ResponseShape map[string]any   `json:"response_shape"`
}

type summaryPayload struct {
	URL              string          `json:"url"`
	Title            string          `json:"title"`
	CanonicalURL     string          `json:"canonical_url,omitempty"`
	HasIframe        bool            `json:"has_iframe"`
	IframeCount      int             `json:"iframe_count"`
	InteractiveCount int             `json:"interactive_count"`
	PageType         string          `json:"page_type,omitempty"`
	Blocked          bool            `json:"blocked"`
	BlockReason      string          `json:"block_reason,omitempty"`
	Headline         string          `json:"headline,omitempty"`
	PublishedAt      string          `json:"published_at,omitempty"`
	PublishedAtRaw   string          `json:"published_at_raw,omitempty"`
	PublishedAtConf  float64         `json:"published_at_confidence,omitempty"`
	TextPreview      string          `json:"text_preview,omitempty"`
	MainCandidates   []mainCandidate `json:"main_candidates"`
}

type mainCandidate struct {
	XPath  string `json:"xpath"`
	Tag    string `json:"tag"`
	Score  int    `json:"score"`
	Reason string `json:"reason"`
}

type domNode struct {
	ID          int               `json:"id"`
	Ref         string            `json:"ref,omitempty"`
	Tag         string            `json:"tag"`
	Text        string            `json:"text"`
	XPath       string            `json:"xpath"`
	Interactive bool              `json:"interactive"`
	Attributes  map[string]string `json:"attributes"`
}

type readSnapshotPayload struct {
	SnapshotID string    `json:"snapshot_id,omitempty"`
	NodeCount  int       `json:"node_count,omitempty"`
	Nodes      []domNode `json:"nodes"`
}

type extractedTextItem struct {
	Text  string `json:"text"`
	XPath string `json:"xpath"`
	Tag   string `json:"tag"`
}

type searchResultsPayload struct {
	URL         string             `json:"url"`
	Title       string             `json:"title"`
	Engine      string             `json:"engine,omitempty"`
	Query       string             `json:"query,omitempty"`
	PageType    string             `json:"page_type,omitempty"`
	Blocked     bool               `json:"blocked"`
	BlockReason string             `json:"block_reason,omitempty"`
	Results     []searchResultItem `json:"results"`
}

type searchResultItem struct {
	Rank                  int     `json:"rank"`
	Title                 string  `json:"title"`
	Href                  string  `json:"href"`
	Domain                string  `json:"domain,omitempty"`
	Snippet               string  `json:"snippet,omitempty"`
	Source                string  `json:"source,omitempty"`
	XPath                 string  `json:"xpath,omitempty"`
	PublishedAt           string  `json:"published_at,omitempty"`
	PublishedAtRaw        string  `json:"published_at_raw,omitempty"`
	PublishedAtConfidence float64 `json:"published_at_confidence,omitempty"`
}

type tabInfo struct {
	Index int    `json:"index"`
	ID    string `json:"id"`
	Title string `json:"title"`
	URL   string `json:"url"`
}

type tabListPayload struct {
	Tabs []tabInfo `json:"tabs"`
}

type tabNewPayload struct {
	Index int    `json:"index"`
	ID    string `json:"id"`
	Title string `json:"title"`
	URL   string `json:"url"`
}

type linkCandidate struct {
	Text  string `json:"text"`
	Href  string `json:"href"`
	XPath string `json:"xpath"`
}

type searchInput struct {
	Query       string `json:"query"`
	Engine      string `json:"engine,omitempty"`
	News        bool   `json:"news,omitempty"`
	Tab         *int   `json:"tab,omitempty"`
	TabFallback string `json:"tab_fallback,omitempty"`
}

type gotoInput struct {
	URL         string `json:"url"`
	Wait        string `json:"wait,omitempty"`
	Tab         *int   `json:"tab,omitempty"`
	TabFallback string `json:"tab_fallback,omitempty"`
}

type readSummaryInput struct {
	Tab         *int   `json:"tab,omitempty"`
	TabFallback string `json:"tab_fallback,omitempty"`
}

type searchResultsInput struct {
	MaxResults      int      `json:"max_results,omitempty"`
	IncludeDomains  []string `json:"include_domains,omitempty"`
	ExcludeDomains  []string `json:"exclude_domains,omitempty"`
	PreferDomains   []string `json:"prefer_domains,omitempty"`
	ExcludePatterns []string `json:"exclude_patterns,omitempty"`
	Tab             *int     `json:"tab,omitempty"`
	TabFallback     string   `json:"tab_fallback,omitempty"`
}

type readXPathInput struct {
	XPath           string `json:"xpath,omitempty"`
	InteractiveOnly bool   `json:"interactive_only,omitempty"`
	Compact         bool   `json:"compact,omitempty"`
	MaxDepth        int    `json:"max_depth,omitempty"`
	Refs            bool   `json:"refs,omitempty"`
	Tab             *int   `json:"tab,omitempty"`
	TabFallback     string `json:"tab_fallback,omitempty"`
}

type extractXPathInput struct {
	XPath          string `json:"xpath,omitempty"`
	Ref            string `json:"ref,omitempty"`
	MaxChars       int    `json:"max_chars,omitempty"`
	MaxNodes       int    `json:"max_nodes,omitempty"`
	TrimWhitespace bool   `json:"trim_whitespace,omitempty"`
	Dedupe         bool   `json:"dedupe,omitempty"`
	Tab            *int   `json:"tab,omitempty"`
	TabFallback    string `json:"tab_fallback,omitempty"`
}

type captureXPathInput struct {
	XPath       string   `json:"xpath"`
	Ref         string   `json:"ref,omitempty"`
	FitContent  bool     `json:"fit_content,omitempty"`
	Padding     int      `json:"padding,omitempty"`
	MinWidth    int      `json:"min_width,omitempty"`
	MinHeight   int      `json:"min_height,omitempty"`
	DPR         *float64 `json:"dpr,omitempty"`
	MaxBytes    int      `json:"max_bytes,omitempty"`
	TaskID      string   `json:"task_id,omitempty"`
	MaxCaptures int      `json:"max_captures,omitempty"`
	Tab         *int     `json:"tab,omitempty"`
	TabFallback string   `json:"tab_fallback,omitempty"`
}

type clickInput struct {
	XPath         string `json:"xpath,omitempty"`
	Label         string `json:"label,omitempty"`
	Ref           string `json:"ref,omitempty"`
	LabelContains bool   `json:"label_contains,omitempty"`
	FirstMatch    bool   `json:"first_match,omitempty"`
	Wait          string `json:"wait,omitempty"`
	WaitAfter     string `json:"wait_after,omitempty"`
	WaitTimeoutMS int    `json:"wait_timeout_ms,omitempty"`
	WaitPollMS    int    `json:"wait_poll_ms,omitempty"`
	StrictWait    bool   `json:"strict_wait,omitempty"`
	Tab           *int   `json:"tab,omitempty"`
	TabFallback   string `json:"tab_fallback,omitempty"`
}

type typeInput struct {
	XPath         string `json:"xpath,omitempty"`
	Label         string `json:"label,omitempty"`
	Ref           string `json:"ref,omitempty"`
	LabelContains bool   `json:"label_contains,omitempty"`
	FirstMatch    bool   `json:"first_match,omitempty"`
	Text          string `json:"text"`
	Tab           *int   `json:"tab,omitempty"`
	TabFallback   string `json:"tab_fallback,omitempty"`
}

type ensureTabInput struct {
	Tab             *int   `json:"tab,omitempty"`
	CreateIfMissing bool   `json:"create_if_missing,omitempty"`
	URL             string `json:"url,omitempty"`
}

type newTabInput struct {
	URL string `json:"url,omitempty"`
}

type resetToBlankInput struct {
	Tab         *int   `json:"tab,omitempty"`
	TabFallback string `json:"tab_fallback,omitempty"`
}

func defaultBridgeConfig() bridgeConfig {
	return bridgeConfig{
		KWDBin:             resolveKWDBin(),
		CaptureDir:         envOrDefault("KWD_OPENCLAW_CAPTURE_DIR", filepath.Join(os.TempDir(), "kwd-openclaw-captures")),
		ExposeCapturePath:  envBoolDefault("KWD_OPENCLAW_EXPOSE_CAPTURE_PATH", false),
		AllowActions:       envBoolDefault("KWD_OPENCLAW_ALLOW_ACTIONS", false),
		AllowedTools:       parseCSVSet(os.Getenv("KWD_OPENCLAW_ALLOWED_TOOLS")),
		DeniedTools:        parseCSVSet(os.Getenv("KWD_OPENCLAW_DENIED_TOOLS")),
		SummaryTimeoutMS:   envIntDefault("KWD_OPENCLAW_SUMMARY_TIMEOUT_MS", 10000),
		DefaultCaptureDPR:  envFloatDefault("KWD_OPENCLAW_CAPTURE_DPR", 1.0),
		DefaultMaxBytes:    envIntDefault("KWD_OPENCLAW_CAPTURE_MAX_BYTES", 300000),
		DefaultMaxCaptures: envIntDefault("KWD_OPENCLAW_CAPTURE_MAX_CAPTURES", 0),
	}
}

func describePlugin(cfg bridgeConfig) pluginManifest {
	return pluginManifest{
		Name:        "kwd-openclaw",
		Version:     "0.1.0",
		Description: "OpenClaw から Kuroko WebDriver を汎用ブラウザ操作ツールとして呼び出す薄い bridge",
		Transport:   "stdio-one-shot-json",
		EntryPoint:  "kwd-openclaw call",
		Tools:       toolCatalog(),
		Permissions: map[string]any{
			"allow_actions_env":   "KWD_OPENCLAW_ALLOW_ACTIONS",
			"allowed_tools_env":   "KWD_OPENCLAW_ALLOWED_TOOLS",
			"denied_tools_env":    "KWD_OPENCLAW_DENIED_TOOLS",
			"capture_dir_env":     "KWD_OPENCLAW_CAPTURE_DIR",
			"kwd_bin_env":         "KWD_BIN",
		},
		Examples: []callRequest{
			{
				Tool:  "read_summary",
				Input: mustMarshalRaw(readSummaryInput{}),
			},
			{
				Tool: "click",
				Input: mustMarshalRaw(clickInput{
					Label:         "検索",
					FirstMatch:    true,
					WaitAfter:     "dom-stable",
					WaitTimeoutMS: 8000,
				}),
			},
		},
		ResponseShape: map[string]any{
			"ok":              "bool",
			"status":          "ok | ok_with_wait_timeout | denied | timeout | invalid_request | error",
			"url":             "string",
			"title":           "string",
			"data":            "toolごとの構造化データ",
			"link_candidates": "href/text/xpath の候補配列",
			"error":           "code/message/details/stderr/exit_code",
			"meta":            "category/mutating/timeout_ms/duration_ms/response_at_utc",
		},
	}
}

func handleCall(ctx context.Context, cfg bridgeConfig, runner kwdRunner, req callRequest) toolResponse {
	start := time.Now()
	def, ok := findToolDefinition(req.Tool)
	if !ok {
		return finalizeResponse(start, cfg, req.Tool, toolResponse{
			RequestID: req.RequestID,
			Tool:      req.Tool,
			OK:        false,
			Status:    statusInvalidRequest,
			Error: &responseError{
				Code:    "unknown_tool",
				Message: fmt.Sprintf("unknown tool: %s", req.Tool),
			},
			Meta: responseMeta{
				Category:  "unknown",
				Mutating:  false,
				TimeoutMS: 0,
			},
		})
	}
	if !toolAllowed(cfg, def) {
		return finalizeResponse(start, cfg, req.Tool, toolResponse{
			RequestID: req.RequestID,
			Tool:      req.Tool,
			OK:        false,
			Status:    statusDenied,
			Error: &responseError{
				Code:    "tool_denied",
				Message: fmt.Sprintf("tool %q is denied by bridge policy", req.Tool),
			},
			Meta: responseMeta{
				Category:  def.Category,
				Mutating:  def.Mutating,
				TimeoutMS: def.DefaultTimeoutMS,
			},
		})
	}

	resp := dispatchTool(ctx, cfg, runner, req, def)
	return finalizeResponse(start, cfg, req.Tool, resp)
}

func dispatchTool(ctx context.Context, cfg bridgeConfig, runner kwdRunner, req callRequest, def toolDefinition) toolResponse {
	switch req.Tool {
	case "search":
		var in searchInput
		if err := unmarshalInput(req.Input, &in); err != nil {
			return invalidInputResponse(req, def, err)
		}
		return runSearch(ctx, cfg, runner, req, def, in)
	case "goto":
		var in gotoInput
		if err := unmarshalInput(req.Input, &in); err != nil {
			return invalidInputResponse(req, def, err)
		}
		return runGoto(ctx, cfg, runner, req, def, in)
	case "read_summary":
		var in readSummaryInput
		if err := unmarshalInput(req.Input, &in); err != nil {
			return invalidInputResponse(req, def, err)
		}
		return runReadSummary(ctx, cfg, runner, req, def, in)
	case "ensure_tab":
		var in ensureTabInput
		if err := unmarshalInput(req.Input, &in); err != nil {
			return invalidInputResponse(req, def, err)
		}
		return runEnsureTab(ctx, cfg, runner, req, def, in)
	case "new_tab":
		var in newTabInput
		if err := unmarshalInput(req.Input, &in); err != nil {
			return invalidInputResponse(req, def, err)
		}
		return runNewTab(ctx, cfg, runner, req, def, in)
	case "reset_to_blank":
		var in resetToBlankInput
		if err := unmarshalInput(req.Input, &in); err != nil {
			return invalidInputResponse(req, def, err)
		}
		return runResetToBlank(ctx, cfg, runner, req, def, in)
	case "search_results":
		var in searchResultsInput
		if err := unmarshalInput(req.Input, &in); err != nil {
			return invalidInputResponse(req, def, err)
		}
		return runSearchResults(ctx, cfg, runner, req, def, in)
	case "read_xpath":
		var in readXPathInput
		if err := unmarshalInput(req.Input, &in); err != nil {
			return invalidInputResponse(req, def, err)
		}
		return runReadXPath(ctx, cfg, runner, req, def, in)
	case "extract_xpath":
		var in extractXPathInput
		if err := unmarshalInput(req.Input, &in); err != nil {
			return invalidInputResponse(req, def, err)
		}
		return runExtractXPath(ctx, cfg, runner, req, def, in)
	case "capture_xpath":
		var in captureXPathInput
		if err := unmarshalInput(req.Input, &in); err != nil {
			return invalidInputResponse(req, def, err)
		}
		return runCaptureXPath(ctx, cfg, runner, req, def, in)
	case "click":
		var in clickInput
		if err := unmarshalInput(req.Input, &in); err != nil {
			return invalidInputResponse(req, def, err)
		}
		return runClick(ctx, cfg, runner, req, def, in)
	case "type":
		var in typeInput
		if err := unmarshalInput(req.Input, &in); err != nil {
			return invalidInputResponse(req, def, err)
		}
		return runType(ctx, cfg, runner, req, def, in)
	default:
		return invalidInputResponse(req, def, fmt.Errorf("unsupported tool"))
	}
}

func resolveExplicitTab(ctx context.Context, runner kwdRunner, req callRequest, def toolDefinition, requested *int, fallback string) (*int, []string, *toolResponse) {
	if requested == nil {
		return nil, nil, nil
	}

	tabs, warn := fetchTabs(ctx, runner)
	if warn != "" {
		resp := toolResponse{
			RequestID: req.RequestID,
			Tool:      req.Tool,
			OK:        false,
			Status:    statusError,
			Error: &responseError{
				Code:    "tab_state_unavailable",
				Message: warn,
			},
			Meta: responseMeta{
				Category:  def.Category,
				Mutating:  def.Mutating,
				TimeoutMS: def.DefaultTimeoutMS,
			},
		}
		return nil, nil, &resp
	}
	if *requested >= 0 && *requested < len(tabs) {
		return requested, nil, nil
	}
	if fallback == "first" && len(tabs) > 0 {
		fallbackIndex := 0
		return &fallbackIndex, []string{fmt.Sprintf("requested tab %d was unavailable; fell back to tab 0", *requested)}, nil
	}
	suggested := 0
	if len(tabs) == 0 {
		suggested = -1
	}
	resp := toolResponse{
		RequestID: req.RequestID,
		Tool:      req.Tool,
		OK:        false,
		Status:    statusError,
		Error: &responseError{
			Code:          "tab_not_found",
			Message:       fmt.Sprintf("requested tab %d is not available", *requested),
			Recoverable:   true,
			RequestedTab:  requested,
			AvailableTabs: tabs,
		},
		Meta: responseMeta{
			Category:  def.Category,
			Mutating:  def.Mutating,
			TimeoutMS: def.DefaultTimeoutMS,
		},
	}
	if suggested >= 0 {
		resp.Error.SuggestedTab = &suggested
	}
	return nil, nil, &resp
}

func runSearch(ctx context.Context, cfg bridgeConfig, runner kwdRunner, req callRequest, def toolDefinition, in searchInput) toolResponse {
	if strings.TrimSpace(in.Query) == "" {
		return invalidInputResponse(req, def, fmt.Errorf("query is required"))
	}
	tab, warnings, errResp := resolveExplicitTab(ctx, runner, req, def, in.Tab, in.TabFallback)
	if errResp != nil {
		return *errResp
	}
	args := []string{"search", in.Query}
	if strings.TrimSpace(in.Engine) != "" {
		args = append(args, "--engine", in.Engine)
	}
	if in.News {
		args = append(args, "--news")
	}
	args = appendTabArg(args, tab)
	result, errResp := runSimpleCommand(ctx, runner, args, def, req)
	if errResp != nil {
		return *errResp
	}

	resp := baseSuccessResponse(req, def, args)
	resp.Warnings = append(resp.Warnings, warnings...)
	resp.Data = map[string]any{
		"query":  in.Query,
		"engine": defaultString(in.Engine, "google"),
		"news":   in.News,
		"stdout": result.Stdout,
	}
	attachSummary(ctx, cfg, runner, tab, &resp)
	attachSearchResults(ctx, runner, searchResultsInput{Tab: tab}, &resp)
	return resp
}

func runGoto(ctx context.Context, cfg bridgeConfig, runner kwdRunner, req callRequest, def toolDefinition, in gotoInput) toolResponse {
	if strings.TrimSpace(in.URL) == "" {
		return invalidInputResponse(req, def, fmt.Errorf("url is required"))
	}
	if err := validateBridgeURL(in.URL); err != nil {
		return invalidInputResponse(req, def, err)
	}
	tab, warnings, errResp := resolveExplicitTab(ctx, runner, req, def, in.Tab, in.TabFallback)
	if errResp != nil {
		return *errResp
	}
	args := []string{"goto", in.URL}
	if strings.TrimSpace(in.Wait) != "" {
		args = append(args, "--wait", in.Wait)
	}
	args = appendTabArg(args, tab)
	result, errResp := runSimpleCommand(ctx, runner, args, def, req)
	if errResp != nil {
		return *errResp
	}

	resp := baseSuccessResponse(req, def, args)
	resp.Warnings = append(resp.Warnings, warnings...)
	resp.Data = map[string]any{
		"requested_url": in.URL,
		"wait":          in.Wait,
		"stdout":        result.Stdout,
	}
	attachSummary(ctx, cfg, runner, tab, &resp)
	return resp
}

func runReadSummary(ctx context.Context, cfg bridgeConfig, runner kwdRunner, req callRequest, def toolDefinition, in readSummaryInput) toolResponse {
	tab, warnings, errResp := resolveExplicitTab(ctx, runner, req, def, in.Tab, in.TabFallback)
	if errResp != nil {
		return *errResp
	}
	args := appendTabArg([]string{"read", "--summary"}, tab)
	result, errResp := runSimpleCommand(ctx, runner, args, def, req)
	if errResp != nil {
		return *errResp
	}
	var summary summaryPayload
	if err := json.Unmarshal([]byte(result.Stdout), &summary); err != nil {
		return commandParseError(req, def, args, result, "summary_parse_failed", err)
	}
	return toolResponse{
		RequestID: req.RequestID,
		Tool:      req.Tool,
		OK:        true,
		Status:    statusOK,
		URL:       summary.URL,
		Title:     summary.Title,
		Data:      summary,
		Warnings:  warnings,
		Meta: responseMeta{
			Category:  def.Category,
			Mutating:  def.Mutating,
			TimeoutMS: def.DefaultTimeoutMS,
		},
	}
}

func runSearchResults(ctx context.Context, cfg bridgeConfig, runner kwdRunner, req callRequest, def toolDefinition, in searchResultsInput) toolResponse {
	tab, warnings, errResp := resolveExplicitTab(ctx, runner, req, def, in.Tab, in.TabFallback)
	if errResp != nil {
		return *errResp
	}
	args := []string{"search-results"}
	if in.MaxResults > 0 {
		args = append(args, "--max-results", strconv.Itoa(in.MaxResults))
	}
	for _, domain := range in.IncludeDomains {
		args = append(args, "--include-domains", domain)
	}
	for _, domain := range in.ExcludeDomains {
		args = append(args, "--exclude-domains", domain)
	}
	for _, domain := range in.PreferDomains {
		args = append(args, "--prefer-domains", domain)
	}
	for _, pattern := range in.ExcludePatterns {
		args = append(args, "--exclude-patterns", pattern)
	}
	args = appendTabArg(args, tab)
	result, errResp := runSimpleCommand(ctx, runner, args, def, req)
	if errResp != nil {
		return *errResp
	}
	var payload searchResultsPayload
	if err := json.Unmarshal([]byte(result.Stdout), &payload); err != nil {
		return commandParseError(req, def, args, result, "search_results_parse_failed", err)
	}
	return toolResponse{
		RequestID: req.RequestID,
		Tool:      req.Tool,
		OK:        true,
		Status:    statusOK,
		URL:       payload.URL,
		Title:     payload.Title,
		Data:      payload,
		Warnings:  warnings,
		Meta: responseMeta{
			Category:  def.Category,
			Mutating:  def.Mutating,
			TimeoutMS: def.DefaultTimeoutMS,
		},
	}
}

func runReadXPath(ctx context.Context, cfg bridgeConfig, runner kwdRunner, req callRequest, def toolDefinition, in readXPathInput) toolResponse {
	tab, warnings, errResp := resolveExplicitTab(ctx, runner, req, def, in.Tab, in.TabFallback)
	if errResp != nil {
		return *errResp
	}
	args := []string{"read"}
	if strings.TrimSpace(in.XPath) != "" {
		args = append(args, "--xpath", in.XPath)
	}
	if in.InteractiveOnly {
		args = append(args, "--interactive-only")
	}
	if in.Compact {
		args = append(args, "--compact")
	}
	if in.MaxDepth > 0 {
		args = append(args, "--max-depth", strconv.Itoa(in.MaxDepth))
	}
	if in.Refs {
		args = append(args, "--refs")
	}
	args = appendTabArg(args, tab)
	result, errResp := runSimpleCommand(ctx, runner, args, def, req)
	if errResp != nil {
		return *errResp
	}
	payload, err := parseReadNodes(result.Stdout)
	if err != nil {
		return commandParseError(req, def, args, result, "read_parse_failed", err)
	}
	data := map[string]any{
		"xpath":      in.XPath,
		"node_count": len(payload.Nodes),
		"nodes":      payload.Nodes,
	}
	if payload.SnapshotID != "" {
		data["snapshot_id"] = payload.SnapshotID
	}
	resp := toolResponse{
		RequestID:      req.RequestID,
		Tool:           req.Tool,
		OK:             true,
		Status:         statusOK,
		Warnings:       warnings,
		Data:           data,
		LinkCandidates: collectLinkCandidates(payload.Nodes),
		Meta: responseMeta{
			Category:  def.Category,
			Mutating:  def.Mutating,
			TimeoutMS: def.DefaultTimeoutMS,
		},
	}
	attachSummary(ctx, cfg, runner, tab, &resp)
	return resp
}

func runExtractXPath(ctx context.Context, cfg bridgeConfig, runner kwdRunner, req callRequest, def toolDefinition, in extractXPathInput) toolResponse {
	if strings.TrimSpace(in.XPath) == "" && strings.TrimSpace(in.Ref) == "" {
		return invalidInputResponse(req, def, fmt.Errorf("xpath or ref is required"))
	}
	tab, warnings, errResp := resolveExplicitTab(ctx, runner, req, def, in.Tab, in.TabFallback)
	if errResp != nil {
		return *errResp
	}
	args := []string{"extract"}
	if strings.TrimSpace(in.XPath) != "" {
		args = append(args, "--xpath", in.XPath)
	}
	if strings.TrimSpace(in.Ref) != "" {
		args = append(args, "--ref", in.Ref)
	}
	if in.MaxChars > 0 {
		args = append(args, "--max-chars", strconv.Itoa(in.MaxChars))
	}
	if in.MaxNodes > 0 {
		args = append(args, "--max-nodes", strconv.Itoa(in.MaxNodes))
	}
	if in.TrimWhitespace {
		args = append(args, "--trim-whitespace")
	}
	if in.Dedupe {
		args = append(args, "--dedupe")
	}
	args = appendTabArg(args, tab)
	result, errResp := runSimpleCommand(ctx, runner, args, def, req)
	if errResp != nil {
		return *errResp
	}
	var items []extractedTextItem
	if err := json.Unmarshal([]byte(result.Stdout), &items); err != nil {
		return commandParseError(req, def, args, result, "extract_parse_failed", err)
	}
	resp := toolResponse{
		RequestID: req.RequestID,
		Tool:      req.Tool,
		OK:        true,
		Status:    statusOK,
		Warnings:  warnings,
		Data: map[string]any{
			"xpath":         in.XPath,
			"ref":           in.Ref,
			"item_count":    len(items),
			"items":         items,
			"combined_text": combineExtractedText(items),
		},
		Meta: responseMeta{
			Category:  def.Category,
			Mutating:  def.Mutating,
			TimeoutMS: def.DefaultTimeoutMS,
		},
	}
	attachSummary(ctx, cfg, runner, tab, &resp)
	return resp
}

func runCaptureXPath(ctx context.Context, cfg bridgeConfig, runner kwdRunner, req callRequest, def toolDefinition, in captureXPathInput) toolResponse {
	if strings.TrimSpace(in.XPath) == "" && strings.TrimSpace(in.Ref) == "" {
		return invalidInputResponse(req, def, fmt.Errorf("xpath or ref is required"))
	}
	tab, warnings, errResp := resolveExplicitTab(ctx, runner, req, def, in.Tab, in.TabFallback)
	if errResp != nil {
		return *errResp
	}
	if err := ensurePrivateDirectory(cfg.CaptureDir); err != nil {
		return invalidInputResponse(req, def, fmt.Errorf("capture dir の作成に失敗しました: %w", err))
	}
	outputPath := filepath.Join(cfg.CaptureDir, fmt.Sprintf("capture-%d.png", time.Now().UTC().UnixNano()))

	args := []string{"capture", "--output", outputPath}
	if strings.TrimSpace(in.XPath) != "" {
		args = append(args, "--xpath", in.XPath)
	}
	if strings.TrimSpace(in.Ref) != "" {
		args = append(args, "--ref", in.Ref)
	}
	if in.FitContent {
		args = append(args, "--fit-content")
	}
	if in.Padding > 0 {
		args = append(args, "--padding", strconv.Itoa(in.Padding))
	}
	if in.MinWidth > 0 {
		args = append(args, "--min-width", strconv.Itoa(in.MinWidth))
	}
	if in.MinHeight > 0 {
		args = append(args, "--min-height", strconv.Itoa(in.MinHeight))
	}
	dpr := cfg.DefaultCaptureDPR
	if in.DPR != nil {
		dpr = *in.DPR
	}
	args = append(args, "--dpr", strconv.FormatFloat(dpr, 'f', -1, 64))
	maxBytes := in.MaxBytes
	if maxBytes <= 0 && cfg.DefaultMaxBytes > 0 {
		maxBytes = cfg.DefaultMaxBytes
	}
	if maxBytes > 0 {
		args = append(args, "--max-bytes", strconv.Itoa(maxBytes))
	}
	maxCaptures := in.MaxCaptures
	if maxCaptures <= 0 && cfg.DefaultMaxCaptures > 0 {
		maxCaptures = cfg.DefaultMaxCaptures
	}
	if maxCaptures > 0 {
		args = append(args, "--max-captures", strconv.Itoa(maxCaptures))
		if strings.TrimSpace(in.TaskID) == "" {
			return invalidInputResponse(req, def, fmt.Errorf("task_id is required when max_captures is enabled"))
		}
		args = append(args, "--task-id", in.TaskID)
	}
	if maxCaptures > 0 {
		args = append(args, "--budget-file", filepath.Join(cfg.CaptureDir, "capture-budget.json"))
	}
	args = appendTabArg(args, tab)

	_, errResp = runSimpleCommand(ctx, runner, args, def, req)
	if errResp != nil {
		return *errResp
	}

	stat, statErr := os.Stat(outputPath)
	captureWarnings := append([]string{}, warnings...)
	if statErr != nil {
		captureWarnings = append(captureWarnings, fmt.Sprintf("capture file の stat に失敗しました: %v", statErr))
	}
	data := map[string]any{
		"xpath":       in.XPath,
		"ref":         in.Ref,
		"bytes":       fileSize(stat),
		"fit_content": in.FitContent,
	}
	if cfg.ExposeCapturePath {
		data["output_path"] = outputPath
	}
	resp := toolResponse{
		RequestID: req.RequestID,
		Tool:      req.Tool,
		OK:        true,
		Status:    statusOK,
		Warnings:  captureWarnings,
		Data: data,
		Meta: responseMeta{
			Category:  def.Category,
			Mutating:  def.Mutating,
			TimeoutMS: def.DefaultTimeoutMS,
		},
	}
	attachSummary(ctx, cfg, runner, tab, &resp)
	return resp
}

func runClick(ctx context.Context, cfg bridgeConfig, runner kwdRunner, req callRequest, def toolDefinition, in clickInput) toolResponse {
	if strings.TrimSpace(in.XPath) == "" && strings.TrimSpace(in.Label) == "" && strings.TrimSpace(in.Ref) == "" {
		return invalidInputResponse(req, def, fmt.Errorf("xpath or label or ref is required"))
	}
	tab, warnings, errResp := resolveExplicitTab(ctx, runner, req, def, in.Tab, in.TabFallback)
	if errResp != nil {
		return *errResp
	}
	args := []string{"click"}
	if strings.TrimSpace(in.XPath) != "" {
		args = append(args, "--xpath", in.XPath)
	}
	if strings.TrimSpace(in.Ref) != "" {
		args = append(args, "--ref", in.Ref)
	}
	if strings.TrimSpace(in.Label) != "" {
		args = append(args, "--label", in.Label)
	}
	if in.LabelContains {
		args = append(args, "--label-contains")
	}
	if in.FirstMatch {
		args = append(args, "--first-match")
	}
	if strings.TrimSpace(in.Wait) != "" {
		args = append(args, "--wait", in.Wait)
	}
	if strings.TrimSpace(in.WaitAfter) != "" {
		args = append(args, "--wait-after", in.WaitAfter)
	}
	if in.WaitTimeoutMS > 0 {
		args = append(args, "--wait-timeout", fmt.Sprintf("%dms", in.WaitTimeoutMS))
	}
	if in.WaitPollMS > 0 {
		args = append(args, "--wait-poll", fmt.Sprintf("%dms", in.WaitPollMS))
	}
	if in.StrictWait {
		args = append(args, "--strict-wait")
	}
	args = appendTabArg(args, tab)

	result, errResp := runSimpleCommand(ctx, runner, args, def, req)
	if errResp != nil {
		return *errResp
	}
	status, diff := parseActionOutput(result.Stdout)
	resp := baseSuccessResponse(req, def, args)
	resp.Status = status
	resp.Warnings = append(resp.Warnings, warnings...)
	resp.Data = map[string]any{
		"diff":   diff,
		"stdout": result.Stdout,
	}
	attachSummary(ctx, cfg, runner, tab, &resp)
	return resp
}

func runType(ctx context.Context, cfg bridgeConfig, runner kwdRunner, req callRequest, def toolDefinition, in typeInput) toolResponse {
	if strings.TrimSpace(in.Text) == "" {
		return invalidInputResponse(req, def, fmt.Errorf("text is required"))
	}
	if strings.TrimSpace(in.XPath) == "" && strings.TrimSpace(in.Label) == "" && strings.TrimSpace(in.Ref) == "" {
		return invalidInputResponse(req, def, fmt.Errorf("xpath or label or ref is required"))
	}
	tab, warnings, errResp := resolveExplicitTab(ctx, runner, req, def, in.Tab, in.TabFallback)
	if errResp != nil {
		return *errResp
	}
	args := []string{"type", "--text", in.Text}
	if strings.TrimSpace(in.XPath) != "" {
		args = append(args, "--xpath", in.XPath)
	}
	if strings.TrimSpace(in.Ref) != "" {
		args = append(args, "--ref", in.Ref)
	}
	if strings.TrimSpace(in.Label) != "" {
		args = append(args, "--label", in.Label)
	}
	if in.LabelContains {
		args = append(args, "--label-contains")
	}
	if in.FirstMatch {
		args = append(args, "--first-match")
	}
	args = appendTabArg(args, tab)

	result, errResp := runSimpleCommand(ctx, runner, args, def, req)
	if errResp != nil {
		return *errResp
	}
	status, diff := parseActionOutput(result.Stdout)
	resp := baseSuccessResponse(req, def, args)
	resp.Status = status
	resp.Warnings = append(resp.Warnings, warnings...)
	resp.Data = map[string]any{
		"diff":   diff,
		"stdout": result.Stdout,
	}
	attachSummary(ctx, cfg, runner, tab, &resp)
	return resp
}

func runEnsureTab(ctx context.Context, cfg bridgeConfig, runner kwdRunner, req callRequest, def toolDefinition, in ensureTabInput) toolResponse {
	if err := validateBridgeURL(in.URL); err != nil {
		return invalidInputResponse(req, def, err)
	}
	tabs, warn := fetchTabs(ctx, runner)
	if warn != "" {
		return toolResponse{
			RequestID: req.RequestID,
			Tool:      req.Tool,
			OK:        false,
			Status:    statusError,
			Error: &responseError{
				Code:    "tab_state_unavailable",
				Message: warn,
			},
			Meta: responseMeta{
				Category:  def.Category,
				Mutating:  def.Mutating,
				TimeoutMS: def.DefaultTimeoutMS,
			},
		}
	}

	requested := 0
	if in.Tab != nil {
		requested = *in.Tab
	}
	if requested >= 0 && requested < len(tabs) {
		return toolResponse{
			RequestID: req.RequestID,
			Tool:      req.Tool,
			OK:        true,
			Status:    statusOK,
			Data: map[string]any{
				"tab":               tabs[requested],
				"requested_tab":     requested,
				"created":           false,
				"available_tabs":    tabs,
				"recoverable_error": false,
			},
			Meta: responseMeta{
				Category:  def.Category,
				Mutating:  def.Mutating,
				TimeoutMS: def.DefaultTimeoutMS,
			},
		}
	}
	if !in.CreateIfMissing {
		reqTab := requested
		suggested := 0
		if len(tabs) == 0 {
			suggested = -1
		}
		resp := toolResponse{
			RequestID: req.RequestID,
			Tool:      req.Tool,
			OK:        false,
			Status:    statusError,
			Error: &responseError{
				Code:          "tab_not_found",
				Message:       fmt.Sprintf("requested tab %d is not available", requested),
				Recoverable:   true,
				RequestedTab:  &reqTab,
				AvailableTabs: tabs,
			},
			Meta: responseMeta{
				Category:  def.Category,
				Mutating:  def.Mutating,
				TimeoutMS: def.DefaultTimeoutMS,
			},
		}
		if suggested >= 0 {
			resp.Error.SuggestedTab = &suggested
		}
		return resp
	}
	return runNewTab(ctx, cfg, runner, req, def, newTabInput{URL: in.URL})
}

func runNewTab(ctx context.Context, cfg bridgeConfig, runner kwdRunner, req callRequest, def toolDefinition, in newTabInput) toolResponse {
	if err := validateBridgeURL(in.URL); err != nil {
		return invalidInputResponse(req, def, err)
	}
	args := []string{"tab", "new"}
	if strings.TrimSpace(in.URL) != "" {
		args = append(args, "--url", in.URL)
	}
	result, errResp := runSimpleCommand(ctx, runner, args, def, req)
	if errResp != nil {
		return *errResp
	}
	var payload tabNewPayload
	if err := json.Unmarshal([]byte(result.Stdout), &payload); err != nil {
		return commandParseError(req, def, args, result, "new_tab_parse_failed", err)
	}
	return toolResponse{
		RequestID: req.RequestID,
		Tool:      req.Tool,
		OK:        true,
		Status:    statusOK,
		URL:       payload.URL,
		Title:     payload.Title,
		Data:      payload,
		Meta: responseMeta{
			Category:  def.Category,
			Mutating:  def.Mutating,
			TimeoutMS: def.DefaultTimeoutMS,
		},
	}
}

func runResetToBlank(ctx context.Context, cfg bridgeConfig, runner kwdRunner, req callRequest, def toolDefinition, in resetToBlankInput) toolResponse {
	tab, warnings, errResp := resolveExplicitTab(ctx, runner, req, def, in.Tab, in.TabFallback)
	if errResp != nil {
		return *errResp
	}
	args := appendTabArg([]string{"tab", "reset"}, tab)
	result, errResp := runSimpleCommand(ctx, runner, args, def, req)
	if errResp != nil {
		return *errResp
	}
	resp := baseSuccessResponse(req, def, args)
	resp.Warnings = append(resp.Warnings, warnings...)
	resp.Data = map[string]any{
		"stdout": result.Stdout,
	}
	attachSummary(ctx, cfg, runner, tab, &resp)
	return resp
}

func parseReadNodes(stdout string) (readSnapshotPayload, error) {
	trimmed := strings.TrimSpace(stdout)
	if strings.HasPrefix(trimmed, "{") {
		var payload readSnapshotPayload
		if err := json.Unmarshal([]byte(trimmed), &payload); err != nil {
			return readSnapshotPayload{}, err
		}
		if payload.NodeCount == 0 {
			payload.NodeCount = len(payload.Nodes)
		}
		return payload, nil
	}
	var nodes []domNode
	if err := json.Unmarshal([]byte(trimmed), &nodes); err != nil {
		return readSnapshotPayload{}, err
	}
	return readSnapshotPayload{Nodes: nodes, NodeCount: len(nodes)}, nil
}

func runSimpleCommand(ctx context.Context, runner kwdRunner, args []string, def toolDefinition, req callRequest) (commandResult, *toolResponse) {
	cmdCtx, cancel := context.WithTimeout(ctx, time.Duration(def.DefaultTimeoutMS)*time.Millisecond)
	defer cancel()

	result, err := runner.Run(cmdCtx, args)
	if err != nil {
		resp := toolResponse{
			RequestID: req.RequestID,
			Tool:      req.Tool,
			OK:        false,
			Status:    statusError,
			Error: &responseError{
				Code:    "kwd_exec_failed",
				Message: err.Error(),
			},
			Meta: responseMeta{
				Category:  def.Category,
				Mutating:  def.Mutating,
				TimeoutMS: def.DefaultTimeoutMS,
			},
		}
		return commandResult{}, &resp
	}
	if result.TimedOut {
		resp := toolResponse{
			RequestID: req.RequestID,
			Tool:      req.Tool,
			OK:        false,
			Status:    statusTimeout,
			Error: &responseError{
				Code:    "kwd_timeout",
				Message: fmt.Sprintf("%s timed out", req.Tool),
				Details: strings.TrimSpace(result.Stderr),
				Stderr:  result.Stderr,
			},
			Meta: responseMeta{
				Category:  def.Category,
				Mutating:  def.Mutating,
				TimeoutMS: def.DefaultTimeoutMS,
			},
		}
		return commandResult{}, &resp
	}
	if result.ExitCode != 0 {
		resp := toolResponse{
			RequestID: req.RequestID,
			Tool:      req.Tool,
			OK:        false,
			Status:    statusError,
			Error: &responseError{
				Code:     classifyKWDError(result.Stderr),
				Message:  firstNonEmptyLine(result.Stderr),
				Details:  strings.TrimSpace(result.Stdout),
				ExitCode: result.ExitCode,
				Stderr:   result.Stderr,
			},
			Meta: responseMeta{
				Category:  def.Category,
				Mutating:  def.Mutating,
				TimeoutMS: def.DefaultTimeoutMS,
			},
		}
		if resp.Error.Message == "" {
			resp.Error.Message = "kwd command failed"
		}
		return commandResult{}, &resp
	}
	return result, nil
}

func attachSummary(ctx context.Context, cfg bridgeConfig, runner kwdRunner, tab *int, resp *toolResponse) {
	summary, warn := fetchSummary(ctx, cfg, runner, tab)
	if warn != "" {
		resp.Warnings = append(resp.Warnings, warn)
		return
	}
	resp.URL = summary.URL
	resp.Title = summary.Title
	if dataMap, ok := resp.Data.(map[string]any); ok {
		dataMap["page_summary"] = summary
	}
}

func attachSearchResults(ctx context.Context, runner kwdRunner, in searchResultsInput, resp *toolResponse) {
	payload, warn := fetchSearchResults(ctx, runner, in)
	if warn != "" {
		resp.Warnings = append(resp.Warnings, warn)
		return
	}
	if dataMap, ok := resp.Data.(map[string]any); ok {
		if len(payload.Results) > 0 {
			dataMap["search_results"] = payload.Results
		}
		dataMap["search_results_meta"] = map[string]any{
			"engine":       payload.Engine,
			"query":        payload.Query,
			"page_type":    payload.PageType,
			"blocked":      payload.Blocked,
			"block_reason": payload.BlockReason,
			"count":        len(payload.Results),
		}
	}
}

func fetchSummary(ctx context.Context, cfg bridgeConfig, runner kwdRunner, tab *int) (summaryPayload, string) {
	args := appendTabArg([]string{"read", "--summary"}, tab)
	summaryCtx, cancel := context.WithTimeout(ctx, time.Duration(cfg.SummaryTimeoutMS)*time.Millisecond)
	defer cancel()
	result, err := runner.Run(summaryCtx, args)
	if err != nil {
		return summaryPayload{}, fmt.Sprintf("page summary の取得に失敗しました: %v", err)
	}
	if result.TimedOut {
		return summaryPayload{}, "page summary の取得が timeout しました"
	}
	if result.ExitCode != 0 {
		return summaryPayload{}, fmt.Sprintf("page summary の取得が失敗しました: %s", strings.TrimSpace(result.Stderr))
	}
	var summary summaryPayload
	if err := json.Unmarshal([]byte(result.Stdout), &summary); err != nil {
		return summaryPayload{}, fmt.Sprintf("page summary の JSON parse に失敗しました: %v", err)
	}
	return summary, ""
}

func fetchSearchResults(ctx context.Context, runner kwdRunner, in searchResultsInput) (searchResultsPayload, string) {
	args := []string{"search-results", "--max-results", "10"}
	args = appendTabArg(args, in.Tab)
	for _, domain := range in.IncludeDomains {
		args = append(args, "--include-domains", domain)
	}
	for _, domain := range in.ExcludeDomains {
		args = append(args, "--exclude-domains", domain)
	}
	for _, domain := range in.PreferDomains {
		args = append(args, "--prefer-domains", domain)
	}
	for _, pattern := range in.ExcludePatterns {
		args = append(args, "--exclude-patterns", pattern)
	}
	searchCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	result, err := runner.Run(searchCtx, args)
	if err != nil {
		return searchResultsPayload{}, fmt.Sprintf("search results の取得に失敗しました: %v", err)
	}
	if result.TimedOut {
		return searchResultsPayload{}, "search results の取得が timeout しました"
	}
	if result.ExitCode != 0 {
		return searchResultsPayload{}, fmt.Sprintf("search results の取得が失敗しました: %s", strings.TrimSpace(result.Stderr))
	}
	var payload searchResultsPayload
	if err := json.Unmarshal([]byte(result.Stdout), &payload); err != nil {
		return searchResultsPayload{}, fmt.Sprintf("search results の JSON parse に失敗しました: %v", err)
	}
	return payload, ""
}

func fetchTabs(ctx context.Context, runner kwdRunner) ([]tabInfo, string) {
	tabCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	result, err := runner.Run(tabCtx, []string{"tab", "list"})
	if err != nil {
		return nil, fmt.Sprintf("tab list の取得に失敗しました: %v", err)
	}
	if result.TimedOut {
		return nil, "tab list の取得が timeout しました"
	}
	if result.ExitCode != 0 {
		return nil, fmt.Sprintf("tab list の取得が失敗しました: %s", strings.TrimSpace(result.Stderr))
	}
	var payload tabListPayload
	if err := json.Unmarshal([]byte(result.Stdout), &payload); err != nil {
		return nil, fmt.Sprintf("tab list の JSON parse に失敗しました: %v", err)
	}
	return payload.Tabs, ""
}

func collectLinkCandidates(nodes []domNode) []linkCandidate {
	seen := map[string]struct{}{}
	links := make([]linkCandidate, 0, 8)
	for _, node := range nodes {
		href := strings.TrimSpace(node.Attributes["href"])
		text := strings.TrimSpace(node.Text)
		if href == "" {
			continue
		}
		key := href + "::" + node.XPath
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		links = append(links, linkCandidate{
			Text:  text,
			Href:  href,
			XPath: node.XPath,
		})
		if len(links) >= 10 {
			break
		}
	}
	return links
}

func combineExtractedText(items []extractedTextItem) string {
	parts := make([]string, 0, len(items))
	for _, item := range items {
		if text := strings.TrimSpace(item.Text); text != "" {
			parts = append(parts, text)
		}
	}
	return strings.Join(parts, "\n")
}

func parseActionOutput(stdout string) (string, string) {
	line := strings.TrimSpace(stdout)
	if line == "" {
		return statusOK, ""
	}
	status := statusOK
	switch {
	case strings.HasPrefix(line, "OK_WITH_WAIT_TIMEOUT"):
		status = statusOKWithWaitTimeout
	case strings.HasPrefix(line, "OK"):
		status = statusOK
	}
	parts := strings.SplitN(line, "| diff:", 2)
	if len(parts) == 2 {
		return status, strings.TrimSpace(parts[1])
	}
	switch {
	case strings.HasPrefix(line, "OK_WITH_WAIT_TIMEOUT"), strings.HasPrefix(line, "OK"):
		return status, ""
	default:
		return status, line
	}
}

func classifyKWDError(stderr string) string {
	msg := strings.TrimSpace(stderr)
	switch {
	case strings.Contains(msg, "複数候補"):
		return "ambiguous_target"
	case strings.Contains(msg, "見つかりません"):
		return "target_not_found"
	case strings.Contains(msg, "ブラウザへの接続に失敗"):
		return "browser_unavailable"
	case strings.Contains(msg, "capture上限に達しました"):
		return "capture_limit_exceeded"
	case strings.Contains(msg, "不明な --wait モード"):
		return "invalid_wait_mode"
	case strings.Contains(msg, "flag needs an argument"), strings.Contains(msg, "required flag"):
		return "invalid_arguments"
	default:
		return "kwd_failed"
	}
}

func invalidInputResponse(req callRequest, def toolDefinition, err error) toolResponse {
	return toolResponse{
		RequestID: req.RequestID,
		Tool:      req.Tool,
		OK:        false,
		Status:    statusInvalidRequest,
		Error: &responseError{
			Code:    "invalid_input",
			Message: err.Error(),
		},
		Meta: responseMeta{
			Category:  def.Category,
			Mutating:  def.Mutating,
			TimeoutMS: def.DefaultTimeoutMS,
		},
	}
}

func commandParseError(req callRequest, def toolDefinition, args []string, result commandResult, code string, err error) toolResponse {
	return toolResponse{
		RequestID: req.RequestID,
		Tool:      req.Tool,
		OK:        false,
		Status:    statusError,
		Error: &responseError{
			Code:    code,
			Message: err.Error(),
			Details: result.Stdout,
			Stderr:  result.Stderr,
		},
		Meta: responseMeta{
			Category:  def.Category,
			Mutating:  def.Mutating,
			TimeoutMS: def.DefaultTimeoutMS,
		},
	}
}

func baseSuccessResponse(req callRequest, def toolDefinition, args []string) toolResponse {
	return toolResponse{
		RequestID: req.RequestID,
		Tool:      req.Tool,
		OK:        true,
		Status:    statusOK,
		Meta: responseMeta{
			Category:  def.Category,
			Mutating:  def.Mutating,
			TimeoutMS: def.DefaultTimeoutMS,
		},
	}
}

func finalizeResponse(start time.Time, cfg bridgeConfig, tool string, resp toolResponse) toolResponse {
	resp.Meta.DurationMS = time.Since(start).Milliseconds()
	resp.Meta.ResponseAtUTC = time.Now().UTC().Format(time.RFC3339)
	return resp
}

func ensurePrivateDirectory(path string) error {
	if err := os.MkdirAll(path, 0o700); err != nil {
		return err
	}
	return os.Chmod(path, 0o700)
}

func toolAllowed(cfg bridgeConfig, def toolDefinition) bool {
	if len(cfg.AllowedTools) > 0 {
		if _, ok := cfg.AllowedTools[def.Name]; !ok {
			return false
		}
	}
	if _, denied := cfg.DeniedTools[def.Name]; denied {
		return false
	}
	if def.Mutating && !cfg.AllowActions {
		return false
	}
	return true
}

func toolCatalog() []toolDefinition {
	return []toolDefinition{
		{
			Name:             "search",
			Description:      "検索エンジンにクエリを投入して結果ページへ遷移する",
			Category:         "navigation",
			Mutating:         false,
			DefaultTimeoutMS: 60000,
			InputSchema: map[string]any{
				"type":     "object",
				"required": []string{"query"},
				"properties": map[string]any{
					"query":        map[string]any{"type": "string"},
					"engine":       map[string]any{"type": "string", "enum": []string{"google", "bing", "perplexity"}},
					"news":         map[string]any{"type": "boolean"},
					"tab":          map[string]any{"type": "integer", "minimum": 0},
					"tab_fallback": map[string]any{"type": "string", "enum": []string{"", "first"}},
				},
			},
		},
		{
			Name:             "ensure_tab",
			Description:      "指定タブの存在確認を行い、必要なら新規タブ作成で回復する",
			Category:         "navigation",
			Mutating:         false,
			DefaultTimeoutMS: 15000,
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"tab":               map[string]any{"type": "integer", "minimum": 0},
					"create_if_missing": map[string]any{"type": "boolean"},
					"url":               map[string]any{"type": "string"},
				},
			},
		},
		{
			Name:             "new_tab",
			Description:      "新規タブを作成して index/id/url を返す",
			Category:         "navigation",
			Mutating:         false,
			DefaultTimeoutMS: 15000,
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"url": map[string]any{"type": "string"},
				},
			},
		},
		{
			Name:             "reset_to_blank",
			Description:      "指定タブを about:blank に戻す",
			Category:         "navigation",
			Mutating:         false,
			DefaultTimeoutMS: 30000,
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"tab":          map[string]any{"type": "integer", "minimum": 0},
					"tab_fallback": map[string]any{"type": "string", "enum": []string{"", "first"}},
				},
			},
		},
		{
			Name:             "search_results",
			Description:      "現在の検索結果ページから title/href/snippet/source を構造化抽出する",
			Category:         "read",
			Mutating:         false,
			DefaultTimeoutMS: 30000,
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"max_results":      map[string]any{"type": "integer", "minimum": 1},
					"include_domains":  map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
					"exclude_domains":  map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
					"prefer_domains":   map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
					"exclude_patterns": map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
					"tab":              map[string]any{"type": "integer", "minimum": 0},
					"tab_fallback":     map[string]any{"type": "string", "enum": []string{"", "first"}},
				},
			},
		},
		{
			Name:             "goto",
			Description:      "指定URLへ遷移する",
			Category:         "navigation",
			Mutating:         false,
			DefaultTimeoutMS: 60000,
			InputSchema: map[string]any{
				"type":     "object",
				"required": []string{"url"},
				"properties": map[string]any{
					"url":          map[string]any{"type": "string"},
					"wait":         map[string]any{"type": "string", "enum": []string{"", "load", "networkidle"}},
					"tab":          map[string]any{"type": "integer", "minimum": 0},
					"tab_fallback": map[string]any{"type": "string", "enum": []string{"", "first"}},
				},
			},
		},
		{
			Name:             "read_summary",
			Description:      "現在ページの軽量サマリを返す",
			Category:         "read",
			Mutating:         false,
			DefaultTimeoutMS: 30000,
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"tab":          map[string]any{"type": "integer", "minimum": 0},
					"tab_fallback": map[string]any{"type": "string", "enum": []string{"", "first"}},
				},
			},
		},
		{
			Name:             "read_xpath",
			Description:      "XPath 範囲の DOM 要約を返す。低コスト filter と refs に対応",
			Category:         "read",
			Mutating:         false,
			DefaultTimeoutMS: 30000,
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"xpath":            map[string]any{"type": "string"},
					"interactive_only": map[string]any{"type": "boolean"},
					"compact":          map[string]any{"type": "boolean"},
					"max_depth":        map[string]any{"type": "integer", "minimum": 1},
					"refs":             map[string]any{"type": "boolean"},
					"tab":              map[string]any{"type": "integer", "minimum": 0},
					"tab_fallback":     map[string]any{"type": "string", "enum": []string{"", "first"}},
				},
			},
		},
		{
			Name:             "extract_xpath",
			Description:      "XPath 範囲の innerText を低コストで抽出する",
			Category:         "read",
			Mutating:         false,
			DefaultTimeoutMS: 30000,
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"xpath":           map[string]any{"type": "string"},
					"ref":             map[string]any{"type": "string"},
					"max_chars":       map[string]any{"type": "integer", "minimum": 1},
					"max_nodes":       map[string]any{"type": "integer", "minimum": 1},
					"trim_whitespace": map[string]any{"type": "boolean"},
					"dedupe":          map[string]any{"type": "boolean"},
					"tab":             map[string]any{"type": "integer", "minimum": 0},
					"tab_fallback":    map[string]any{"type": "string", "enum": []string{"", "first"}},
				},
			},
		},
		{
			Name:             "capture_xpath",
			Description:      "XPath または ref 範囲の PNG キャプチャを取得する",
			Category:         "capture",
			Mutating:         false,
			DefaultTimeoutMS: 30000,
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"xpath":        map[string]any{"type": "string"},
					"ref":          map[string]any{"type": "string"},
					"fit_content":  map[string]any{"type": "boolean"},
					"padding":      map[string]any{"type": "integer", "minimum": 0},
					"min_width":    map[string]any{"type": "integer", "minimum": 1},
					"min_height":   map[string]any{"type": "integer", "minimum": 1},
					"dpr":          map[string]any{"type": "number", "minimum": 1, "maximum": 3},
					"max_bytes":    map[string]any{"type": "integer", "minimum": 1},
					"task_id":      map[string]any{"type": "string"},
					"max_captures": map[string]any{"type": "integer", "minimum": 1},
					"tab":          map[string]any{"type": "integer", "minimum": 0},
					"tab_fallback": map[string]any{"type": "string", "enum": []string{"", "first"}},
				},
			},
		},
		{
			Name:             "click",
			Description:      "XPath または label 解決で要素をクリックする",
			Category:         "action",
			Mutating:         true,
			DefaultTimeoutMS: 30000,
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"xpath":           map[string]any{"type": "string"},
					"label":           map[string]any{"type": "string"},
					"ref":             map[string]any{"type": "string"},
					"label_contains":  map[string]any{"type": "boolean"},
					"first_match":     map[string]any{"type": "boolean"},
					"wait":            map[string]any{"type": "string", "enum": []string{"", "visible"}},
					"wait_after":      map[string]any{"type": "string"},
					"wait_timeout_ms": map[string]any{"type": "integer", "minimum": 1},
					"wait_poll_ms":    map[string]any{"type": "integer", "minimum": 1},
					"strict_wait":     map[string]any{"type": "boolean"},
					"tab":             map[string]any{"type": "integer", "minimum": 0},
					"tab_fallback":    map[string]any{"type": "string", "enum": []string{"", "first"}},
				},
			},
		},
		{
			Name:             "type",
			Description:      "XPath または label 解決で要素へ文字列入力する",
			Category:         "action",
			Mutating:         true,
			DefaultTimeoutMS: 30000,
			InputSchema: map[string]any{
				"type":     "object",
				"required": []string{"text"},
				"properties": map[string]any{
					"xpath":          map[string]any{"type": "string"},
					"label":          map[string]any{"type": "string"},
					"ref":            map[string]any{"type": "string"},
					"label_contains": map[string]any{"type": "boolean"},
					"first_match":    map[string]any{"type": "boolean"},
					"text":           map[string]any{"type": "string"},
					"tab":            map[string]any{"type": "integer", "minimum": 0},
					"tab_fallback":   map[string]any{"type": "string", "enum": []string{"", "first"}},
				},
			},
		},
	}
}

func findToolDefinition(name string) (toolDefinition, bool) {
	for _, def := range toolCatalog() {
		if def.Name == name {
			return def, true
		}
	}
	return toolDefinition{}, false
}

func unmarshalInput(raw json.RawMessage, out any) error {
	if len(bytes.TrimSpace(raw)) == 0 {
		raw = []byte("{}")
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(out); err != nil {
		return err
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		if err == nil {
			return fmt.Errorf("input must contain a single JSON value")
		}
		return err
	}
	return nil
}

func validateBridgeURL(raw string) error {
	value := strings.TrimSpace(raw)
	if value == "" || value == "about:blank" {
		return nil
	}
	parsed, err := url.Parse(value)
	if err != nil {
		return fmt.Errorf("invalid url: %w", err)
	}
	switch parsed.Scheme {
	case "http", "https":
		if parsed.Host == "" {
			return fmt.Errorf("url must include a host")
		}
	default:
		return fmt.Errorf("url scheme %q is not allowed by the bridge", parsed.Scheme)
	}
	return nil
}

func resolveKWDBin() string {
	if v := strings.TrimSpace(os.Getenv("KWD_BIN")); v != "" {
		return v
	}
	candidates := []string{
		filepath.Join(".", "bin", "kwd"),
		"kwd",
	}
	for _, candidate := range candidates {
		if strings.Contains(candidate, string(filepath.Separator)) {
			if st, err := os.Stat(candidate); err == nil && !st.IsDir() {
				return candidate
			}
			continue
		}
		if path, err := exec.LookPath(candidate); err == nil {
			return path
		}
	}
	return filepath.Join(".", "bin", "kwd")
}

func (r execKWDRunner) Run(ctx context.Context, args []string) (commandResult, error) {
	cmd := exec.CommandContext(ctx, r.bin, args...)
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	res := commandResult{
		Stdout: strings.TrimSpace(stdout.String()),
		Stderr: strings.TrimSpace(stderr.String()),
	}

	if err == nil {
		return res, nil
	}
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		res.TimedOut = true
		return res, nil
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		res.ExitCode = exitErr.ExitCode()
		return res, nil
	}
	return res, err
}

func appendTabArg(args []string, tab *int) []string {
	if tab == nil {
		return args
	}
	return append(args, "--tab", strconv.Itoa(*tab))
}

func parseCSVSet(v string) map[string]struct{} {
	out := map[string]struct{}{}
	for _, part := range strings.Split(v, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		out[part] = struct{}{}
	}
	return out
}

func envOrDefault(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func envBoolDefault(key string, fallback bool) bool {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	switch strings.ToLower(v) {
	case "1", "true", "yes", "on":
		return true
	case "0", "false", "no", "off":
		return false
	default:
		return fallback
	}
}

func envIntDefault(key string, fallback int) int {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}

func envFloatDefault(key string, fallback float64) float64 {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	n, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return fallback
	}
	return n
}

func defaultString(v, fallback string) string {
	if strings.TrimSpace(v) == "" {
		return fallback
	}
	return v
}

func firstNonEmptyLine(text string) string {
	for _, line := range strings.Split(text, "\n") {
		if trimmed := strings.TrimSpace(line); trimmed != "" {
			return trimmed
		}
	}
	return ""
}

func fileSize(st os.FileInfo) int64 {
	if st == nil {
		return 0
	}
	return st.Size()
}

func mustMarshalRaw(v any) json.RawMessage {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return b
}
