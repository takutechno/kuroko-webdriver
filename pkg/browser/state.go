package browser

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

type SnapshotState struct {
	SnapshotID       string            `json:"snapshot_id"`
	URL              string            `json:"url"`
	Title            string            `json:"title"`
	BodyTextLength   int               `json:"body_text_length"`
	InteractiveCount int               `json:"interactive_count"`
	Refs             map[string]string `json:"refs"`
}

func stateDir() (string, error) {
	if dir := strings.TrimSpace(os.Getenv("KWD_STATE_DIR")); dir != "" {
		return filepath.Clean(dir), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "Library/Application Support/kuroko-webdriver"), nil
}

func lastTargetPath() (string, error) {
	dir, err := stateDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "last_tab_id"), nil
}

func loadLastTargetID() (string, error) {
	path, err := lastTargetPath()
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil
		}
		return "", err
	}
	return strings.TrimSpace(string(data)), nil
}

func saveLastTargetID(id string) {
	if id == "" {
		return
	}
	path, err := lastTargetPath()
	if err != nil {
		return
	}
	_ = os.MkdirAll(filepath.Dir(path), 0755)
	_ = os.WriteFile(path, []byte(id), 0600)
}

func clearLastTargetID() {
	path, err := lastTargetPath()
	if err != nil {
		return
	}
	_ = os.Remove(path)
}

func CurrentTargetID() (string, error) {
	return loadLastTargetID()
}

func snapshotStatePath(targetID string) (string, error) {
	dir, err := stateDir()
	if err != nil {
		return "", err
	}
	replacer := strings.NewReplacer("/", "_", "\\", "_", ":", "_")
	name := replacer.Replace(strings.TrimSpace(targetID))
	return filepath.Join(dir, "snapshots", name+".json"), nil
}

func LoadSnapshotState(targetID string) (SnapshotState, error) {
	if strings.TrimSpace(targetID) == "" {
		return SnapshotState{}, os.ErrNotExist
	}
	path, err := snapshotStatePath(targetID)
	if err != nil {
		return SnapshotState{}, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return SnapshotState{}, err
	}
	var state SnapshotState
	if err := json.Unmarshal(data, &state); err != nil {
		return SnapshotState{}, err
	}
	if state.Refs == nil {
		state.Refs = map[string]string{}
	}
	return state, nil
}

func SaveSnapshotState(targetID string, state SnapshotState) error {
	if strings.TrimSpace(targetID) == "" {
		return nil
	}
	path, err := snapshotStatePath(targetID)
	if err != nil {
		return err
	}
	if state.Refs == nil {
		state.Refs = map[string]string{}
	}
	data, err := json.Marshal(state)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}

func ClearSnapshotState(targetID string) error {
	if strings.TrimSpace(targetID) == "" {
		return nil
	}
	path, err := snapshotStatePath(targetID)
	if err != nil {
		return err
	}
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}
