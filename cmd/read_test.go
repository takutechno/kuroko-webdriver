package cmd

import "testing"

func TestReadCmdFlags(t *testing.T) {
	cmd := readCmd

	if cmd.Flags().Lookup("tab") == nil {
		t.Error("read command missing 'tab' flag")
	}
	if cmd.Flags().Lookup("xpath") == nil {
		t.Error("read command missing 'xpath' flag")
	}
	if cmd.Flags().Lookup("summary") == nil {
		t.Error("read command missing 'summary' flag")
	}
	if cmd.Flags().Lookup("interactive-only") == nil {
		t.Error("read command missing 'interactive-only' flag")
	}
	if cmd.Flags().Lookup("compact") == nil {
		t.Error("read command missing 'compact' flag")
	}
	if cmd.Flags().Lookup("max-depth") == nil {
		t.Error("read command missing 'max-depth' flag")
	}
	if cmd.Flags().Lookup("refs") == nil {
		t.Error("read command missing 'refs' flag")
	}
}
