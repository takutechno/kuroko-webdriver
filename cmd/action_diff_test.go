package cmd

import "testing"

func TestSummarizeActionDiff(t *testing.T) {
	before := actionSnapshot{
		URL:          "https://example.com/a",
		Title:        "A",
		Checked:      true,
		Value:        "x",
		AriaExpanded: "false",
		Disabled:     false,
	}
	after := actionSnapshot{
		URL:          "https://example.com/b",
		Title:        "B",
		Checked:      false,
		Value:        "y",
		AriaExpanded: "true",
		Disabled:     true,
	}

	got := summarizeActionDiff(before, after)
	if got == "" || got == "no-observable-change" {
		t.Fatalf("expected diff text, got %q", got)
	}
}

func TestSummarizeActionDiff_NoChange(t *testing.T) {
	before := actionSnapshot{URL: "u", Title: "t", Value: "v"}
	after := before
	got := summarizeActionDiff(before, after)
	if got != "no-observable-change" {
		t.Fatalf("expected no-observable-change, got %q", got)
	}
}
