package cmd

import (
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestStartCmd_Run(t *testing.T) {
	originalExec := execCommand
	originalWait := waitForDevToolsReadyFunc
	originalResolve := resolveChromePathFunc
	originalEnsurePrivateDir := ensurePrivateDirFunc
	t.Cleanup(func() {
		execCommand = originalExec
		waitForDevToolsReadyFunc = originalWait
		resolveChromePathFunc = originalResolve
		ensurePrivateDirFunc = originalEnsurePrivateDir
	})

	var capturedPath string
	var capturedArgs []string
	execCommand = func(name string, args ...string) *exec.Cmd {
		capturedPath = name
		capturedArgs = args
		return exec.Command("true")
	}
	resolveChromePathFunc = func() (string, error) {
		return "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome", nil
	}
	ensurePrivateDirFunc = func(string) error { return nil }
	waitForDevToolsReadyFunc = func(host string, timeout, interval time.Duration) error {
		return nil
	}

	err := startCmd.RunE(startCmd, []string{})
	if err != nil {
		t.Fatalf("RunE failed: %v", err)
	}

	if capturedPath != "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" {
		t.Errorf("Unexpected chrome path: %s", capturedPath)
	}

	expectedFlags := []string{
		"--disable-blink-features=AutomationControlled",
		"--exclude-switches=enable-automation",
		"--remote-debugging-port=9222",
		"--remote-debugging-address=127.0.0.1",
	}
	for _, expected := range expectedFlags {
		found := false
		for _, arg := range capturedArgs {
			if strings.Contains(arg, expected) {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Expected flag %s not found in %v", expected, capturedArgs)
		}
	}
}

func TestStartCmd_Run_WithUserAgent(t *testing.T) {
	originalExec := execCommand
	originalWait := waitForDevToolsReadyFunc
	originalResolve := resolveChromePathFunc
	originalEnsurePrivateDir := ensurePrivateDirFunc
	t.Cleanup(func() {
		execCommand = originalExec
		waitForDevToolsReadyFunc = originalWait
		resolveChromePathFunc = originalResolve
		ensurePrivateDirFunc = originalEnsurePrivateDir
	})

	var capturedArgs []string
	execCommand = func(name string, args ...string) *exec.Cmd {
		capturedArgs = args
		return exec.Command("true")
	}
	resolveChromePathFunc = func() (string, error) {
		return "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome", nil
	}
	ensurePrivateDirFunc = func(string) error { return nil }
	waitForDevToolsReadyFunc = func(host string, timeout, interval time.Duration) error {
		return nil
	}

	startCmd.Flags().Set("user-agent", "Mozilla/5.0 CustomUA")
	t.Cleanup(func() { _ = startCmd.Flags().Set("user-agent", "") })

	err := startCmd.RunE(startCmd, []string{})
	if err != nil {
		t.Fatalf("RunE failed: %v", err)
	}

	found := false
	for _, arg := range capturedArgs {
		if strings.Contains(arg, "--user-agent=Mozilla/5.0 CustomUA") {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("Expected user-agent flag not found in %v", capturedArgs)
	}
}
