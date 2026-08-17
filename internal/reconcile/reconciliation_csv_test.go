package reconcile

import (
	"bytes"
	"context"
	"encoding/csv"
	"os"
	"path/filepath"
	"testing"
)

// TestReconciliationCSVContainsEveryProcessedDocument pins the public contract
// of the reconciliation table produced by a successful run: the file must hold
// a header row followed by exactly one row per processed document, and every
// processed document id must be present.
func TestReconciliationCSVContainsEveryProcessedDocument(t *testing.T) {
	opts := setupScenario(t)

	rep, err := Run(context.Background(), opts)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if rep.Summary.ProcessedCount == 0 {
		t.Fatalf("scenario processed no documents: %+v", rep.Summary)
	}

	path := filepath.Join(opts.OutputDir, "reconciliation.csv")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read reconciliation.csv: %v", err)
	}
	if len(data) == 0 {
		t.Fatalf("reconciliation.csv is empty (0 bytes), want a header row plus %d document row(s)", rep.Summary.ProcessedCount)
	}

	records, err := csv.NewReader(bytes.NewReader(data)).ReadAll()
	if err != nil {
		t.Fatalf("parse reconciliation.csv (%d bytes): %v", len(data), err)
	}
	if want := rep.Summary.ProcessedCount + 1; len(records) != want {
		t.Fatalf("reconciliation.csv has %d row(s), want %d (1 header + %d document row(s)); content=%q",
			len(records), want, rep.Summary.ProcessedCount, string(data))
	}
	if records[0][0] != "doc_id" {
		t.Fatalf("first column of the header row is %q, want %q", records[0][0], "doc_id")
	}

	got := make(map[string]bool, len(records)-1)
	for _, row := range records[1:] {
		got[row[0]] = true
	}
	for _, e := range rep.Entries {
		if !got[e.DocID] {
			t.Fatalf("document %s is missing from reconciliation.csv; rows=%v", e.DocID, records)
		}
	}
}
