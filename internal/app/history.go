// Package app implements the Application Layer for Callsmith.
package app

import (
	"time"

	"github.com/ashprao/callsmith/internal/auth"
	"github.com/ashprao/callsmith/internal/persistence"
)

// HistoryManager wraps persistence.HistoryStore with higher-level operations.
type HistoryManager struct {
	store *persistence.HistoryStore
}

// NewHistoryManager constructs a HistoryManager backed by the given store.
func NewHistoryManager(store *persistence.HistoryStore) *HistoryManager {
	return &HistoryManager{store: store}
}

// Record builds a HistoryRecord from session and response and persists it.
// Errors are swallowed here — history failures must not interrupt the user.
func (m *HistoryManager) Record(session Session, resp Response) {
	r := persistence.HistoryRecord{
		Method:         string(session.Method),
		URL:            session.URL,
		StatusCode:     resp.StatusCode,
		ResponseTimeMs: resp.ResponseTimeMs,
		Timestamp:      time.Now(),
		Headers:        copyMap(session.Headers),
		QueryParams:    copyMap(session.QueryParams),
		Body:           session.Body,
		AuthMode:       string(session.AuthMode),
		AWSProfile:     session.AWSProfile,
		AWSRegion:      session.AWSRegion,
	}
	m.store.Add(r)
	_ = m.store.Flush()
}

// Entries returns history records newest-first.
func (m *HistoryManager) Entries() []persistence.HistoryRecord {
	return m.store.List()
}

// Sessions converts all history records to Sessions, newest-first.
func (m *HistoryManager) Sessions() []Session {
	records := m.store.List()
	out := make([]Session, len(records))
	for i, r := range records {
		out[i] = m.RestoreSession(r)
	}
	return out
}

// Clear removes all history records.
func (m *HistoryManager) Clear() error {
	m.store.Clear()
	return m.store.Flush()
}

// RestoreSession converts a HistoryRecord back into a Session suitable for
// loading into the composer.
func (m *HistoryManager) RestoreSession(r persistence.HistoryRecord) Session {
	s := NewSession()
	s.Method = HTTPMethod(r.Method)
	s.URL = r.URL
	s.Headers = copyMap(r.Headers)
	s.QueryParams = copyMap(r.QueryParams)
	s.Body = r.Body
	s.AuthMode = auth.AuthMode(r.AuthMode)
	s.AWSProfile = r.AWSProfile
	s.AWSRegion = r.AWSRegion
	s.StatusCode = r.StatusCode
	s.Timestamp = r.Timestamp
	return s
}

func copyMap(m map[string]string) map[string]string {
	out := make(map[string]string, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}
