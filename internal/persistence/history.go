// Package persistence handles local storage of application state for Callsmith.
package persistence

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

const maxHistoryEntries = 50

// HistoryRecord is a completed request snapshot stored between launches.
// It never contains credentials or session tokens.
type HistoryRecord struct {
	Version        int               `json:"version"`
	Method         string            `json:"method"`
	URL            string            `json:"url"`
	StatusCode     int               `json:"status_code"`
	ResponseTimeMs int64             `json:"response_time_ms"`
	Timestamp      time.Time         `json:"timestamp"`
	Headers        map[string]string `json:"headers"`
	QueryParams    map[string]string `json:"query_params"`
	Body           string            `json:"body"`
	AuthMode       string            `json:"auth_mode"`
	AWSProfile     string            `json:"aws_profile,omitempty"`
	AWSRegion      string            `json:"aws_region,omitempty"`
}

// historyFile is the on-disk representation with a top-level version field.
type historyFile struct {
	Version int             `json:"version"`
	Records []HistoryRecord `json:"records"`
}

// HistoryStore manages the request history list.
type HistoryStore struct {
	records []HistoryRecord
}

// NewHistoryStore loads history from disk. If the file is missing, a fresh
// empty store is returned.
func NewHistoryStore() (*HistoryStore, error) {
	path, err := historyPath()
	if err != nil {
		return &HistoryStore{}, nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &HistoryStore{}, nil
		}
		return &HistoryStore{}, fmt.Errorf("read history file: %w", err)
	}

	var hf historyFile
	if err := json.Unmarshal(data, &hf); err != nil {
		// Corrupt history is non-fatal — start fresh.
		return &HistoryStore{}, nil
	}
	return &HistoryStore{records: hf.Records}, nil
}

// Add appends a record, dropping the oldest if the cap is exceeded.
func (s *HistoryStore) Add(r HistoryRecord) {
	r.Version = 1
	s.records = append(s.records, r)
	if len(s.records) > maxHistoryEntries {
		s.records = s.records[len(s.records)-maxHistoryEntries:]
	}
}

// List returns records newest-first.
func (s *HistoryStore) List() []HistoryRecord {
	out := make([]HistoryRecord, len(s.records))
	for i, r := range s.records {
		out[len(s.records)-1-i] = r
	}
	return out
}

// Clear removes all records from memory. Call Flush to persist.
func (s *HistoryStore) Clear() {
	s.records = nil
}

// Flush writes the current records to disk.
func (s *HistoryStore) Flush() error {
	path, err := historyPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("create config dir: %w", err)
	}
	hf := historyFile{Version: 1, Records: s.records}
	data, err := json.MarshalIndent(hf, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal history: %w", err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return fmt.Errorf("write history file: %w", err)
	}
	return nil
}

// historyPath returns the absolute path for the history file.
func historyPath() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("locate config dir: %w", err)
	}
	return filepath.Join(base, appDirName, "history.json"), nil
}
