package browser

import (
	"path/filepath"
	"testing"
)

func TestStatePathsUseKWDStateDir(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("KWD_STATE_DIR", dir)

	lastTarget, err := lastTargetPath()
	if err != nil {
		t.Fatalf("lastTargetPath() error = %v", err)
	}
	if want := filepath.Join(dir, "last_tab_id"); lastTarget != want {
		t.Fatalf("lastTargetPath() = %q, want %q", lastTarget, want)
	}

	snapshot, err := snapshotStatePath("page:1/2")
	if err != nil {
		t.Fatalf("snapshotStatePath() error = %v", err)
	}
	if want := filepath.Join(dir, "snapshots", "page_1_2.json"); snapshot != want {
		t.Fatalf("snapshotStatePath() = %q, want %q", snapshot, want)
	}
}
