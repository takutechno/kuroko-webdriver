package cmd

import (
	"testing"
)

func TestCaptureCmdFlags(t *testing.T) {
	cmd := captureCmd

	// Reset flags for test
	// Note: In a real scenario, we might want to create a fresh command or user SetArgs/ResetFlags
	// But since it's a global var in this package, we just check default values or if flags exist.

	fullFlag := cmd.Flags().Lookup("full")
	if fullFlag == nil {
		t.Error("capture command missing 'full' flag")
	}

	outputFlag := cmd.Flags().Lookup("output")
	if outputFlag == nil {
		t.Error("capture command missing 'output' flag")
	}
	if outputFlag.DefValue != "screenshot.png" {
		t.Errorf("expected default output to be 'screenshot.png', got %s", outputFlag.DefValue)
	}

	tabFlag := cmd.Flags().Lookup("tab")
	if tabFlag == nil {
		t.Error("capture command missing 'tab' flag")
	}

	xpathFlag := cmd.Flags().Lookup("xpath")
	if xpathFlag == nil {
		t.Error("capture command missing 'xpath' flag")
	}
	if xpathFlag.DefValue != "" {
		t.Errorf("expected default xpath to be empty, got %s", xpathFlag.DefValue)
	}
	if cmd.Flags().Lookup("ref") == nil {
		t.Error("capture command missing 'ref' flag")
	}

	if cmd.Flags().Lookup("fit-content") == nil {
		t.Error("capture command missing 'fit-content' flag")
	}
	if cmd.Flags().Lookup("padding") == nil {
		t.Error("capture command missing 'padding' flag")
	}
	if cmd.Flags().Lookup("min-width") == nil {
		t.Error("capture command missing 'min-width' flag")
	}
	if cmd.Flags().Lookup("min-height") == nil {
		t.Error("capture command missing 'min-height' flag")
	}
	if cmd.Flags().Lookup("dpr") == nil {
		t.Error("capture command missing 'dpr' flag")
	}
	if cmd.Flags().Lookup("max-bytes") == nil {
		t.Error("capture command missing 'max-bytes' flag")
	}
	if cmd.Flags().Lookup("max-captures") == nil {
		t.Error("capture command missing 'max-captures' flag")
	}
	if cmd.Flags().Lookup("task-id") == nil {
		t.Error("capture command missing 'task-id' flag")
	}
	if cmd.Flags().Lookup("budget-file") == nil {
		t.Error("capture command missing 'budget-file' flag")
	}
}

// Additional tests for runE would require mocking browser.AttachToTabByIndex which is hard in this structure
// without interface injection. E2E tests cover the logic.
