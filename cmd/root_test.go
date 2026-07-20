package cmd

import "testing"

func TestRootCommandVersionDefault(t *testing.T) {
	if rootCmd.Version != "dev" {
		t.Fatalf("expected default version to be dev, got %q", rootCmd.Version)
	}
}
