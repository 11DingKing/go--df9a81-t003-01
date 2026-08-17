package document

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLoadDocuments(t *testing.T) {
	dir := t.TempDir()
	docs := []TradeInDocument{
		{DocID: "D002", StoreID: "S1", OldGoldWeight: 5, Purity: "999", NewGoldPrice: 5000, NewProductCode: "G1", TradeTime: time.Now()},
		{DocID: "D001", StoreID: "S1", OldGoldWeight: 10, Purity: "916", NewGoldPrice: 6000, NewProductCode: "G2", TradeTime: time.Now()},
	}
	b, _ := json.Marshal(docs)
	if err := os.WriteFile(filepath.Join(dir, "docs.json"), b, 0o644); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadDir(dir)
	if err != nil {
		t.Fatalf("LoadDir: %v", err)
	}
	if len(loaded) != 2 || loaded[0].DocID != "D001" {
		t.Fatalf("expected sorted D001 first, got %v", loaded)
	}
}

func TestLoadDocumentsMissingDir(t *testing.T) {
	if _, err := LoadDir(filepath.Join(t.TempDir(), "nope")); err == nil {
		t.Fatal("expected error for missing dir")
	}
}

func TestParseDocumentInvalid(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "bad.json"), []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadDir(dir); err == nil {
		t.Fatal("expected parse error for malformed json")
	}
}
