package cmd

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSmoke_StartGotoExtract(t *testing.T) {
	if os.Getenv("KWD_RUN_SMOKE") != "1" {
		t.Skip("set KWD_RUN_SMOKE=1 to run smoke test")
	}

	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get cwd: %v", err)
	}
	kwdPath := filepath.Join(wd, "bin", "kwd")
	if _, err := os.Stat(kwdPath); err != nil {
		t.Fatalf("kwd binary not found: %s", kwdPath)
	}

	for i := 0; i < 10; i++ {
		if out, err := runCommand(kwdPath, "start", "--retry", "3", "--wait-ready-timeout", "15s"); err != nil {
			t.Fatalf("start failed on iteration %d: %v\n%s", i+1, err, out)
		}
		if out, err := runWithRetry(3, time.Second, kwdPath, "goto", "https://example.com", "--wait", "load"); err != nil {
			t.Fatalf("goto failed on iteration %d: %v\n%s", i+1, err, out)
		}
		out, err := runWithRetry(3, time.Second, kwdPath, "extract", "--xpath", "//h1", "--max-chars", "80", "--trim-whitespace", "--dedupe")
		if err != nil {
			t.Fatalf("extract failed on iteration %d: %v\n%s", i+1, err, out)
		}
		if !strings.Contains(out, "Example Domain") {
			t.Fatalf("unexpected extract output on iteration %d: %s", i+1, out)
		}
	}
}

func runWithRetry(retry int, interval time.Duration, name string, args ...string) (string, error) {
	var lastOut string
	var lastErr error
	for attempt := 0; attempt <= retry; attempt++ {
		out, err := runCommand(name, args...)
		if err == nil {
			return out, nil
		}
		lastOut = out
		lastErr = err
		time.Sleep(interval)
	}
	return lastOut, lastErr
}

func runCommand(name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	out, err := cmd.CombinedOutput()
	return string(out), err
}
