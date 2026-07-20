package cmd

import (
	"testing"

	"github.com/spf13/cobra"
)

func TestResolveTabSelection_DefaultUsesLastUsed(t *testing.T) {
	cmd := &cobra.Command{Use: "test"}
	addTabFlag(cmd)

	index, preferLastUsed, fallbackFirst, err := resolveTabSelection(cmd)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if index != 0 {
		t.Fatalf("expected default fallback index 0, got %d", index)
	}
	if !preferLastUsed {
		t.Fatal("expected omitted --tab to prefer last-used tab")
	}
	if fallbackFirst {
		t.Fatal("expected default selection not to enable fallback")
	}
}

func TestResolveTabSelection_ExplicitZeroUsesFirstTab(t *testing.T) {
	cmd := &cobra.Command{Use: "test"}
	addTabFlag(cmd)
	if err := cmd.Flags().Set("tab", "0"); err != nil {
		t.Fatalf("failed to set tab flag: %v", err)
	}

	index, preferLastUsed, fallbackFirst, err := resolveTabSelection(cmd)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if index != 0 {
		t.Fatalf("expected explicit index 0, got %d", index)
	}
	if preferLastUsed {
		t.Fatal("expected explicit --tab to disable last-used override")
	}
	if fallbackFirst {
		t.Fatal("expected explicit --tab without flag not to enable fallback")
	}
}

func TestResolveTabSelection_ExplicitFallbackFirst(t *testing.T) {
	cmd := &cobra.Command{Use: "test"}
	addTabFlag(cmd)
	if err := cmd.Flags().Set("tab", "3"); err != nil {
		t.Fatalf("failed to set tab flag: %v", err)
	}
	if err := cmd.Flags().Set("tab-fallback", "first"); err != nil {
		t.Fatalf("failed to set tab-fallback flag: %v", err)
	}

	index, preferLastUsed, fallbackFirst, err := resolveTabSelection(cmd)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if index != 3 {
		t.Fatalf("expected explicit index 3, got %d", index)
	}
	if preferLastUsed {
		t.Fatal("expected explicit --tab to disable last-used override")
	}
	if !fallbackFirst {
		t.Fatal("expected fallback-first to be enabled")
	}
}
