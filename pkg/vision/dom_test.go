package vision_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/takutechno/kuroko-webdriver/pkg/vision"

	"github.com/chromedp/chromedp"
)

func TestExtractDOM(t *testing.T) {
	// Setup a headless browser for testing
	ctx, cancel := chromedp.NewContext(context.Background())
	defer cancel()

	// Ensure the browser is closed after test
	ctx, cancel = context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	// Sample HTML to test extraction
	htmlContent := `
	<!DOCTYPE html>
	<html>
	<body>
		<header>
			<a id="link1" href="/login">Login</a>
		</header>
		<main>
			<h1>Welcome</h1>
			<input name="q" type="text" />
			<button id="submit">Search</button>
			<div style="display:none">Hidden</div>
		</main>
	</body>
	</html>
	`

	var resultJSON string
	err := chromedp.Run(ctx,
		chromedp.Navigate("about:blank"),
		chromedp.ActionFunc(func(ctx context.Context) error {
			// Inject HTML
			frameTree, err := chromedp.Targets(ctx)
			if err != nil {
				return err
			}
			// finding the first target to attach
			// simpler: use Evaluate to set document.body.innerHTML
			_ = frameTree
			return chromedp.Evaluate("document.write(`"+htmlContent+"`)", nil).Do(ctx)
		}),
		// Wait for body to be populated
		chromedp.WaitVisible("body", chromedp.ByQuery),
		// Run extraction
		vision.ExtractDOM(&resultJSON),
	)

	if err != nil {
		t.Fatalf("Failed to extract DOM: %v", err)
	}

	// Verify JSON structure
	var elements []map[string]interface{}
	if err := json.Unmarshal([]byte(resultJSON), &elements); err != nil {
		t.Fatalf("Failed to unmarshal result JSON: %v", err)
	}

	// Assertions based on the requirements:
	// 1. Link (Login)
	// 2. Text (Welcome)
	// 3. Input (q)
	// 4. Button (Search)
	// Hidden div should be ignored.

	foundLink := false
	foundInput := false
	foundHidden := false
	foundRect := false

	for _, el := range elements {
		tag, _ := el["tag"].(string)
		text, _ := el["text"].(string)

		if tag == "a" && text == "Login" {
			foundLink = true
			if el["interactive"] != true {
				t.Error("Link should be interactive")
			}
			if actionable, ok := el["directly_actionable"].(bool); !ok || !actionable {
				t.Errorf("Expected top-level link to be directly actionable, got %#v", el["directly_actionable"])
			}
			if framePath, ok := el["frame_path"].([]interface{}); !ok || len(framePath) != 0 {
				t.Errorf("Expected empty frame_path for top-level link, got %#v", el["frame_path"])
			}
			// simplistic check for xpath validity
			xpath, _ := el["xpath"].(string)
			if !strings.HasPrefix(xpath, "/") {
				t.Errorf("Invalid xpath for link: %s", xpath)
			}
			if attrs, ok := el["attributes"].(map[string]interface{}); ok {
				if _, ok := attrs["aria-label"]; !ok {
					t.Error("Expected aria-label key in attributes")
				}
				if _, ok := attrs["alt"]; !ok {
					t.Error("Expected alt key in attributes")
				}
				if _, ok := attrs["title"]; !ok {
					t.Error("Expected title key in attributes")
				}
				if _, ok := attrs["placeholder"]; !ok {
					t.Error("Expected placeholder key in attributes")
				}
			} else {
				t.Error("Expected attributes object")
			}
			if rect, ok := el["rect"].(map[string]interface{}); ok {
				if _, ok := rect["width"]; ok {
					foundRect = true
				}
			} else {
				t.Error("Expected rect object")
			}
		}
		if tag == "input" {
			foundInput = true
		}
		if text == "Hidden" {
			foundHidden = true
		}
	}

	if !foundLink {
		t.Error("Failed to find Login link")
	}
	if !foundInput {
		t.Error("Failed to find Input")
	}
	if foundHidden {
		t.Error("Should not include hidden elements")
	}
	if !foundRect {
		t.Error("Expected rect fields in output")
	}
}

func TestExtractTextByXPath_FindsNodesInIframe(t *testing.T) {
	ctx, cancel := chromedp.NewContext(context.Background())
	defer cancel()

	ctx, cancel = context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	const setupFrameHTML = `
		(() => {
			document.body.innerHTML = '';
			const frame = document.createElement('iframe');
			frame.srcdoc = '<!doctype html><html><body><a href="#inside">inside-link</a></body></html>';
			document.body.appendChild(frame);
		})();
	`

	var resultJSON string
	err := chromedp.Run(ctx,
		chromedp.Navigate("about:blank"),
		chromedp.WaitVisible("body", chromedp.ByQuery),
		chromedp.Evaluate(setupFrameHTML, nil),
		chromedp.Sleep(500*time.Millisecond),
		vision.ExtractTextByXPath(&resultJSON, "//a", 1000),
	)
	if err != nil {
		t.Fatalf("ExtractTextByXPath failed: %v", err)
	}

	var nodes []map[string]interface{}
	if err := json.Unmarshal([]byte(resultJSON), &nodes); err != nil {
		t.Fatalf("Failed to unmarshal JSON: %v", err)
	}
	if len(nodes) == 0 {
		t.Fatalf("Expected non-empty result for iframe links, got: %s", resultJSON)
	}
	node := nodes[0]
	if got := node["text"]; got != "inside-link" {
		t.Fatalf("Expected iframe anchor text 'inside-link', got: %#v", got)
	}
	if actionable, ok := node["directly_actionable"].(bool); !ok || actionable {
		t.Fatalf("Expected iframe extract result to be non-actionable, got %#v", node["directly_actionable"])
	}
	framePath, ok := node["frame_path"].([]interface{})
	if !ok || len(framePath) != 1 {
		t.Fatalf("Expected one frame path entry, got %#v", node["frame_path"])
	}
}

func TestExtractDOM_FindsNodesInIframe(t *testing.T) {
	ctx, cancel := chromedp.NewContext(context.Background())
	defer cancel()

	ctx, cancel = context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	const setupFrameHTML = `
		(() => {
			document.body.innerHTML = '';
			const frame = document.createElement('iframe');
			frame.srcdoc = '<!doctype html><html><body><button id="inside">inside-button</button></body></html>';
			document.body.appendChild(frame);
		})();
	`

	var resultJSON string
	err := chromedp.Run(ctx,
		chromedp.Navigate("about:blank"),
		chromedp.WaitVisible("body", chromedp.ByQuery),
		chromedp.Evaluate(setupFrameHTML, nil),
		chromedp.Sleep(500*time.Millisecond),
		vision.ExtractDOM(&resultJSON),
	)
	if err != nil {
		t.Fatalf("ExtractDOM failed: %v", err)
	}

	var elements []map[string]interface{}
	if err := json.Unmarshal([]byte(resultJSON), &elements); err != nil {
		t.Fatalf("Failed to unmarshal result JSON: %v", err)
	}

	found := false
	for _, el := range elements {
		tag, _ := el["tag"].(string)
		text, _ := el["text"].(string)
		if tag == "button" && text == "inside-button" {
			framePath, _ := el["frame_path"].([]interface{})
			if len(framePath) != 1 {
				t.Fatalf("Expected iframe button to include frame_path, got %#v", el["frame_path"])
			}
			if actionable, ok := el["directly_actionable"].(bool); !ok || actionable {
				t.Fatalf("Expected iframe button to be non-actionable, got %#v", el["directly_actionable"])
			}
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("Expected iframe button in ExtractDOM output, got: %s", resultJSON)
	}
}

func TestExtractDOM_MarksShadowElementsAsNonActionable(t *testing.T) {
	ctx, cancel := chromedp.NewContext(context.Background())
	defer cancel()

	ctx, cancel = context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	const setupShadowHTML = `
		(() => {
			document.body.innerHTML = '<div id="host"></div>';
			const host = document.getElementById('host');
			const root = host.attachShadow({ mode: 'open' });
			const button = document.createElement('button');
			button.textContent = 'shadow-button';
			root.appendChild(button);
		})();
	`

	var resultJSON string
	err := chromedp.Run(ctx,
		chromedp.Navigate("about:blank"),
		chromedp.WaitVisible("body", chromedp.ByQuery),
		chromedp.Evaluate(setupShadowHTML, nil),
		chromedp.Sleep(200*time.Millisecond),
		vision.ExtractDOM(&resultJSON),
	)
	if err != nil {
		t.Fatalf("ExtractDOM failed: %v", err)
	}

	var elements []map[string]interface{}
	if err := json.Unmarshal([]byte(resultJSON), &elements); err != nil {
		t.Fatalf("Failed to unmarshal result JSON: %v", err)
	}

	for _, el := range elements {
		tag, _ := el["tag"].(string)
		text, _ := el["text"].(string)
		if tag == "button" && text == "shadow-button" {
			if actionable, ok := el["directly_actionable"].(bool); !ok || actionable {
				t.Fatalf("Expected shadow button to be non-actionable, got %#v", el["directly_actionable"])
			}
			hosts, ok := el["shadow_host_path"].([]interface{})
			if !ok || len(hosts) != 1 {
				t.Fatalf("Expected shadow_host_path to contain host xpath, got %#v", el["shadow_host_path"])
			}
			return
		}
	}

	t.Fatalf("Expected shadow button in ExtractDOM output, got: %s", resultJSON)
}
