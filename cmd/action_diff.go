package cmd

import (
	"context"
	"fmt"
	"strings"

	"github.com/chromedp/chromedp"
)

type actionSnapshot struct {
	URL          string `json:"url"`
	Title        string `json:"title"`
	Found        bool   `json:"found"`
	Checked      bool   `json:"checked"`
	Value        string `json:"value"`
	AriaExpanded string `json:"ariaExpanded"`
	Disabled     bool   `json:"disabled"`
}

func captureActionSnapshot(ctx context.Context, xpath string) (actionSnapshot, error) {
	var snap actionSnapshot
	js := fmt.Sprintf(`(function() {
		const x = %q;
		const el = document.evaluate(x, document, null, XPathResult.FIRST_ORDERED_NODE_TYPE, null).singleNodeValue;
		const found = !!el;
		const value = (el && "value" in el) ? String(el.value || "") : "";
		const checked = !!(el && "checked" in el && el.checked);
		const ariaExpanded = el ? (el.getAttribute("aria-expanded") || "") : "";
		const disabled = !!(el && "disabled" in el && el.disabled);
		return {
			url: location.href || "",
			title: document.title || "",
			found: found,
			checked: checked,
			value: value,
			ariaExpanded: ariaExpanded,
			disabled: disabled
		};
	})()`, xpath)
	if err := chromedp.Run(ctx, chromedp.Evaluate(js, &snap)); err != nil {
		return actionSnapshot{}, err
	}
	return snap, nil
}

func summarizeActionDiff(before, after actionSnapshot) string {
	parts := make([]string, 0, 5)
	if before.URL != after.URL {
		parts = append(parts, fmt.Sprintf("url %q->%q", before.URL, after.URL))
	}
	if before.Title != after.Title {
		parts = append(parts, fmt.Sprintf("title %q->%q", before.Title, after.Title))
	}
	if before.Checked != after.Checked {
		parts = append(parts, fmt.Sprintf("checked %t->%t", before.Checked, after.Checked))
	}
	if before.Value != after.Value {
		parts = append(parts, fmt.Sprintf("value %q->%q", before.Value, after.Value))
	}
	if before.AriaExpanded != after.AriaExpanded {
		parts = append(parts, fmt.Sprintf("aria-expanded %q->%q", before.AriaExpanded, after.AriaExpanded))
	}
	if before.Disabled != after.Disabled {
		parts = append(parts, fmt.Sprintf("disabled %t->%t", before.Disabled, after.Disabled))
	}
	if len(parts) == 0 {
		return "no-observable-change"
	}
	return strings.Join(parts, "; ")
}
