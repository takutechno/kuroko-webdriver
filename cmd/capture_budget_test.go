package cmd

import (
	"path/filepath"
	"testing"
)

func TestCaptureBudgetLoadSave(t *testing.T) {
	path := filepath.Join(t.TempDir(), "budget.json")

	st, err := loadCaptureBudget(path)
	if err != nil {
		t.Fatalf("loadCaptureBudget failed: %v", err)
	}
	if len(st.Counts) != 0 {
		t.Fatalf("expected empty counts, got %v", st.Counts)
	}

	st.Counts[captureBudgetKey("task-1", 0)] = 1
	if err := saveCaptureBudget(path, st); err != nil {
		t.Fatalf("saveCaptureBudget failed: %v", err)
	}

	st2, err := loadCaptureBudget(path)
	if err != nil {
		t.Fatalf("loadCaptureBudget failed: %v", err)
	}
	if st2.Counts[captureBudgetKey("task-1", 0)] != 1 {
		t.Fatalf("expected count=1, got %d", st2.Counts[captureBudgetKey("task-1", 0)])
	}
}
