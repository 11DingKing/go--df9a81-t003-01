package state

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

// DocStatus is the processing status of a document.
type DocStatus string

const (
	StatusPending   DocStatus = "pending"
	StatusProcessed DocStatus = "processed"
	StatusManual    DocStatus = "manual"
	StatusError     DocStatus = "error"
)

// BatchStatus is the overall batch status.
type BatchStatus string

const (
	BatchRunning   BatchStatus = "running"
	BatchCompleted BatchStatus = "completed"
	BatchFailed    BatchStatus = "failed"
)

// DocResult is the stored result for a processed document.
type DocResult struct {
	OldGoldDiscount float64 `json:"old_gold_discount,omitempty"`
	NewProductCode  string  `json:"new_product_code,omitempty"`
	NewProductPrice float64 `json:"new_product_price,omitempty"`
	ExchangeDiff    float64 `json:"exchange_diff,omitempty"`
	VAT             float64 `json:"vat,omitempty"`
	Surtax          float64 `json:"surtax,omitempty"`
	Consumption     float64 `json:"consumption,omitempty"`
	TotalTax        float64 `json:"total_tax,omitempty"`
	Reason          string  `json:"reason,omitempty"`
}

// DocState is the persisted state of a single document.
type DocState struct {
	DocID     string    `json:"doc_id"`
	Status    DocStatus `json:"status"`
	Result    DocResult `json:"result,omitempty"`
	Attempts  int       `json:"attempts"`
	LastError string    `json:"last_error,omitempty"`
	UpdatedAt time.Time `json:"updated_at"`
}

// OperationEntry is an audit log entry.
type OperationEntry struct {
	Time    time.Time `json:"time"`
	BatchID string    `json:"batch_id"`
	DocID   string    `json:"doc_id"`
	Action  string    `json:"action"`
	Detail  string    `json:"detail,omitempty"`
}

// BatchState is the full persisted state of a reconciliation batch.
type BatchState struct {
	BatchID      string               `json:"batch_id"`
	InputHash    string               `json:"input_hash"`
	ConfigHash   string               `json:"config_hash"`
	DryRun       bool                 `json:"dry_run"`
	StartedAt    time.Time            `json:"started_at"`
	UpdatedAt    time.Time            `json:"updated_at"`
	Status       BatchStatus          `json:"status"`
	Documents    map[string]*DocState `json:"documents"`
	OperationLog []OperationEntry     `json:"operation_log"`

	mu sync.Mutex `json:"-"`
}

// New creates a fresh batch state.
func New(batchID, inputHash, configHash string, dryRun bool) *BatchState {
	now := time.Now()
	return &BatchState{
		BatchID:    batchID,
		InputHash:  inputHash,
		ConfigHash: configHash,
		DryRun:     dryRun,
		StartedAt:  now,
		UpdatedAt:  now,
		Status:     BatchRunning,
		Documents:  make(map[string]*DocState),
	}
}

// Load reads a batch state from disk. Returns (nil, nil) when absent.
func Load(path string) (*BatchState, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("read state: %w", err)
	}
	var s BatchState
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("parse state: %w", err)
	}
	if s.Documents == nil {
		s.Documents = make(map[string]*DocState)
	}
	return &s, nil
}

// Save writes the batch state to disk atomically.
func (s *BatchState) Save(path string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("mkdir state: %w", err)
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// Log appends an audit entry (thread-safe).
func (s *BatchState) Log(docID, action, detail string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.OperationLog = append(s.OperationLog, OperationEntry{
		Time:    time.Now(),
		BatchID: s.BatchID,
		DocID:   docID,
		Action:  action,
		Detail:  detail,
	})
}

// IsProcessed reports whether a document has already been finalized.
func (s *BatchState) IsProcessed(docID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	d, ok := s.Documents[docID]
	if !ok {
		return false
	}
	return d.Status == StatusProcessed || d.Status == StatusManual
}

// SetDoc records a document's state (thread-safe).
func (s *BatchState) SetDoc(docID string, status DocStatus, result DocResult, errMsg string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	d, ok := s.Documents[docID]
	if !ok {
		d = &DocState{DocID: docID}
		s.Documents[docID] = d
	}
	d.Status = status
	d.Result = result
	d.LastError = errMsg
	d.Attempts++
	d.UpdatedAt = now
	s.UpdatedAt = now
}

// MarkComplete sets the batch status to completed.
func (s *BatchState) MarkComplete() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Status = BatchCompleted
	s.UpdatedAt = time.Now()
}

// MarkFailed sets the batch status to failed.
func (s *BatchState) MarkFailed() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Status = BatchFailed
	s.UpdatedAt = time.Now()
}

// PendingDocIDs returns doc IDs not yet finalized, in sorted order.
func (s *BatchState) PendingDocIDs(all []string) []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	var pending []string
	for _, id := range all {
		d, ok := s.Documents[id]
		if !ok || (d.Status != StatusProcessed && d.Status != StatusManual) {
			pending = append(pending, id)
		}
	}
	sort.Strings(pending)
	return pending
}

// ProcessedResults returns results for finalized documents (processed + manual).
func (s *BatchState) ProcessedResults() map[string]DocState {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make(map[string]DocState, len(s.Documents))
	for id, d := range s.Documents {
		if d.Status == StatusProcessed || d.Status == StatusManual {
			out[id] = *d
		}
	}
	return out
}

// Counts returns the number of documents by terminal status.
func (s *BatchState) Counts() (processed, manual, errored int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, d := range s.Documents {
		switch d.Status {
		case StatusProcessed:
			processed++
		case StatusManual:
			manual++
		case StatusError:
			errored++
		}
	}
	return
}

// AuditLog returns a copy of the operation log.
func (s *BatchState) AuditLog() []OperationEntry {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]OperationEntry, len(s.OperationLog))
	copy(out, s.OperationLog)
	return out
}
