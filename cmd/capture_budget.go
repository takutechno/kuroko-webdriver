package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type captureBudgetState struct {
	Counts map[string]int `json:"counts"`
}

func defaultCaptureBudgetFile() string {
	return filepath.Join(os.TempDir(), "kwd-capture-budget.json")
}

func loadCaptureBudget(path string) (captureBudgetState, error) {
	if path == "" {
		path = defaultCaptureBudgetFile()
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return captureBudgetState{Counts: map[string]int{}}, nil
		}
		return captureBudgetState{}, err
	}
	var st captureBudgetState
	if err := json.Unmarshal(data, &st); err != nil {
		return captureBudgetState{}, err
	}
	if st.Counts == nil {
		st.Counts = map[string]int{}
	}
	return st, nil
}

func saveCaptureBudget(path string, st captureBudgetState) error {
	if path == "" {
		path = defaultCaptureBudgetFile()
	}
	if st.Counts == nil {
		st.Counts = map[string]int{}
	}
	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0600)
}

func captureBudgetKey(taskID string, tab int) string {
	return fmt.Sprintf("%s#tab:%d", taskID, tab)
}
