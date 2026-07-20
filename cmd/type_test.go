package cmd

import "testing"

func TestTypeCmdFlags(t *testing.T) {
	cmd := typeCmd

	if cmd.Flags().Lookup("xpath") == nil {
		t.Error("type command missing 'xpath' flag")
	}
	if cmd.Flags().Lookup("label") == nil {
		t.Error("type command missing 'label' flag")
	}
	if cmd.Flags().Lookup("ref") == nil {
		t.Error("type command missing 'ref' flag")
	}
	if cmd.Flags().Lookup("label-contains") == nil {
		t.Error("type command missing 'label-contains' flag")
	}
	if cmd.Flags().Lookup("first-match") == nil {
		t.Error("type command missing 'first-match' flag")
	}
	if cmd.Flags().Lookup("text") == nil {
		t.Error("type command missing 'text' flag")
	}
}
