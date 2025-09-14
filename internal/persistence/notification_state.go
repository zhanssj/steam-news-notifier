package persistence

import (
	"encoding/json"
	"os"
)

type NotifiedState struct {
	LastNotified map[int]string `json:"last_notified"`
}

func Load(path string) (*NotifiedState, error) {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return &NotifiedState{LastNotified: make(map[int]string)}, nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var s NotifiedState
	if err = json.Unmarshal(data, &s); err != nil {
		return nil, err
	}

	return &s, nil
}

func Save(path string, s *NotifiedState) error {
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}
