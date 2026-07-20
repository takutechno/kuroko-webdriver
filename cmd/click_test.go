package cmd

import "testing"

func TestClickCmdFlags(t *testing.T) {
	cmd := clickCmd

	if cmd.Flags().Lookup("xpath") == nil {
		t.Error("click command missing 'xpath' flag")
	}
	if cmd.Flags().Lookup("wait") == nil {
		t.Error("click command missing 'wait' flag")
	}
	if cmd.Flags().Lookup("label") == nil {
		t.Error("click command missing 'label' flag")
	}
	if cmd.Flags().Lookup("ref") == nil {
		t.Error("click command missing 'ref' flag")
	}
	if cmd.Flags().Lookup("label-contains") == nil {
		t.Error("click command missing 'label-contains' flag")
	}
	if cmd.Flags().Lookup("first-match") == nil {
		t.Error("click command missing 'first-match' flag")
	}
	if cmd.Flags().Lookup("wait-after") == nil {
		t.Error("click command missing 'wait-after' flag")
	}
	if cmd.Flags().Lookup("wait-timeout") == nil {
		t.Error("click command missing 'wait-timeout' flag")
	}
	if cmd.Flags().Lookup("wait-poll") == nil {
		t.Error("click command missing 'wait-poll' flag")
	}
	if cmd.Flags().Lookup("strict-wait") == nil {
		t.Error("click command missing 'strict-wait' flag")
	}
}

func TestResolveActionTargetXPath_Validation(t *testing.T) {
	_, err := resolveActionTargetXPath(nil, "", "", "", false, false)
	if err == nil {
		t.Fatal("expected error when target is empty")
	}
	_, err = resolveActionTargetXPath(nil, "//a", "ログイン", "", false, false)
	if err == nil {
		t.Fatal("expected error when xpath and label are both set")
	}
	_, err = resolveActionTargetXPath(nil, "//a", "", "@r123-1", false, false)
	if err == nil {
		t.Fatal("expected error when xpath and ref are both set")
	}
	got, err := resolveActionTargetXPath(nil, "//a[@id='x']", "", "", false, false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "//a[@id='x']" {
		t.Fatalf("unexpected target: %q", got)
	}
}

func TestParseWaitAfter(t *testing.T) {
	cases := []struct {
		in      string
		wantErr bool
	}{
		{"none", false},
		{"dom-stable", false},
		{"network-idle", false},
		{"selector:#main", false},
		{"xpath://main", false},
		{"text-change:完了", false},
		{"selector:", true},
		{"xpath:", true},
		{"text-change:", true},
		{"unknown", true},
	}

	for _, tc := range cases {
		_, err := parseWaitAfter(tc.in)
		if tc.wantErr && err == nil {
			t.Errorf("expected error for %q", tc.in)
		}
		if !tc.wantErr && err != nil {
			t.Errorf("unexpected error for %q: %v", tc.in, err)
		}
	}
}
