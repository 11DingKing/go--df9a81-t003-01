package state

import (
	"path/filepath"
	"testing"
)

func TestStatePersistence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	s := New("batch1", "ih", "ch", false)
	s.SetDoc("D1", StatusProcessed, DocResult{OldGoldDiscount: 100}, "")
	s.Log("D1", "process", "ok")
	if err := s.Save(path); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.BatchID != "batch1" {
		t.Fatalf("batch id mismatch: %s", loaded.BatchID)
	}
	if !loaded.IsProcessed("D1") {
		t.Fatal("expected D1 processed after reload")
	}
	if len(loaded.AuditLog()) != 1 {
		t.Fatalf("expected 1 log entry, got %d", len(loaded.AuditLog()))
	}
}

func TestIdempotentSkip(t *testing.T) {
	s := New("b", "i", "c", false)
	s.SetDoc("D1", StatusProcessed, DocResult{}, "")
	if !s.IsProcessed("D1") {
		t.Fatal("expected processed")
	}
	pending := s.PendingDocIDs([]string{"D1", "D2"})
	if len(pending) != 1 || pending[0] != "D2" {
		t.Fatalf("expected only D2 pending, got %v", pending)
	}
}

func TestResume(t *testing.T) {
	s := New("b", "i", "c", false)
	s.SetDoc("D1", StatusProcessed, DocResult{}, "")
	s.SetDoc("D2", StatusError, DocResult{}, "boom")
	pending := s.PendingDocIDs([]string{"D1", "D2", "D3"})
	if len(pending) != 2 {
		t.Fatalf("expected 2 pending (D2,D3), got %v", pending)
	}
	processed, manual, errored := s.Counts()
	if processed != 1 || errored != 1 || manual != 0 {
		t.Fatalf("counts mismatch: p=%d m=%d e=%d", processed, manual, errored)
	}
}

func TestOperationLog(t *testing.T) {
	s := New("b", "i", "c", false)
	for i := 0; i < 5; i++ {
		s.Log("D1", "checkpoint", "")
	}
	if len(s.AuditLog()) != 5 {
		t.Fatalf("expected 5 log entries, got %d", len(s.AuditLog()))
	}
	if len(s.ProcessedResults()) != 0 {
		t.Fatalf("expected no results, got %d", len(s.ProcessedResults()))
	}
}
