package reconcile

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/goldtool/goldtool/internal/config"
	"github.com/goldtool/goldtool/internal/document"
	"github.com/goldtool/goldtool/internal/state"
)

func setupScenario(t *testing.T) Options {
	t.Helper()
	dir := t.TempDir()
	cfg := &config.Config{
		Price: config.PriceConfig{
			BenchmarkPrice: 500,
			Window: config.TimeWindow{
				Start: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
				End:   time.Date(2026, 1, 31, 23, 59, 59, 0, time.UTC),
			},
		},
		Purities: []config.PurityFactor{
			{Code: "999", Label: "足金", Factor: 0.99},
			{Code: "916", Label: "22K", Factor: 0.91},
		},
		Tax: config.TaxConfig{
			VATRate: 0.13, PriceInclusive: true, SurtaxRate: 0.12,
			ConsumptionRate: 0.05, TaxBase: "difference",
		},
		Inventory: config.InventoryConfig{
			Products: []config.ProductEntry{
				{Code: "G001", Name: "项链", Weight: 10, BasePrice: 5000},
				{Code: "G002", Name: "手镯", Weight: 20, BasePrice: 10000},
			},
		},
	}
	b, _ := json.Marshal(cfg)
	os.WriteFile(filepath.Join(dir, "config.json"), b, 0o644)

	inputDir := filepath.Join(dir, "input")
	os.MkdirAll(inputDir, 0o755)
	docs := []document.TradeInDocument{
		{DocID: "D001", StoreID: "S1", StoreName: "总店", OldGoldWeight: 10, Purity: "999", NewGoldPrice: 6000, LaborFee: 200, NewProductCode: "G001", TradeTime: time.Date(2026, 1, 15, 10, 0, 0, 0, time.UTC)},
		{DocID: "D002", StoreID: "S2", StoreName: "分店", OldGoldWeight: 5, Purity: "916", NewGoldPrice: 5500, LaborFee: 100, NewProductCode: "G002", TradeTime: time.Date(2026, 1, 15, 11, 0, 0, 0, time.UTC)},
	}
	db, _ := json.Marshal(docs)
	os.WriteFile(filepath.Join(inputDir, "docs.json"), db, 0o644)

	return Options{
		InputDir:   inputDir,
		ConfigPath: filepath.Join(dir, "config.json"),
		OutputDir:  filepath.Join(dir, "out"),
		StateDir:   filepath.Join(dir, "state"),
		Mode:       ModeReal,
		Workers:    2,
	}
}

func TestRealRun(t *testing.T) {
	opts := setupScenario(t)
	rep, err := Run(context.Background(), opts)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if rep.Summary.ProcessedCount != 2 {
		t.Fatalf("expected 2 processed, got %d", rep.Summary.ProcessedCount)
	}
	if rep.Summary.ManualCount != 0 {
		t.Fatalf("expected 0 manual, got %d", rep.Summary.ManualCount)
	}
	for _, f := range []string{"compliance_report.json", "reconciliation.csv", "store_ledger.csv"} {
		if _, err := os.Stat(filepath.Join(opts.OutputDir, f)); err != nil {
			t.Fatalf("expected output file %s: %v", f, err)
		}
	}
}

func TestIdempotentReRun(t *testing.T) {
	opts := setupScenario(t)
	rep1, err := Run(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}
	rep2, err := Run(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}
	if rep1.Summary.ProcessedCount != rep2.Summary.ProcessedCount {
		t.Fatalf("idempotency broken: %d vs %d", rep1.Summary.ProcessedCount, rep2.Summary.ProcessedCount)
	}
}

func TestDryRun(t *testing.T) {
	opts := setupScenario(t)
	opts.Mode = ModeDryRun
	rep, err := Run(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}
	if !rep.Summary.DryRun {
		t.Fatal("expected dry-run report")
	}
	if _, err := os.Stat(filepath.Join(opts.OutputDir, "preview", "compliance_report.json")); err != nil {
		t.Fatalf("expected preview output: %v", err)
	}
	if _, err := os.Stat(filepath.Join(opts.OutputDir, "compliance_report.json")); err == nil {
		t.Fatal("dry-run should not write formal output")
	}
}

func TestManualProcessing(t *testing.T) {
	opts := setupScenario(t)
	docs := []document.TradeInDocument{
		{DocID: "D003", StoreID: "S1", StoreName: "总店", OldGoldWeight: 8, Purity: "333", NewGoldPrice: 4000, NewProductCode: "G001", TradeTime: time.Date(2026, 1, 15, 10, 0, 0, 0, time.UTC)},
		{DocID: "D004", StoreID: "S1", StoreName: "总店", OldGoldWeight: 8, Purity: "999", NewGoldPrice: 4000, NewProductCode: "G001", TradeTime: time.Date(2025, 1, 15, 10, 0, 0, 0, time.UTC)},
	}
	db, _ := json.Marshal(docs)
	os.WriteFile(filepath.Join(opts.InputDir, "extra.json"), db, 0o644)
	rep, err := Run(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Summary.ManualCount != 2 {
		t.Fatalf("expected 2 manual, got %d", rep.Summary.ManualCount)
	}
}

func TestResumeAfterFailure(t *testing.T) {
	opts := setupScenario(t)
	cfg, _ := config.Load(opts.ConfigPath)
	docs, _ := document.LoadDir(opts.InputDir)
	bid := BatchID(docs, cfg, opts.Mode)
	statePath := filepath.Join(opts.StateDir, bid+".json")
	os.MkdirAll(opts.StateDir, 0o755)
	st := state.New(bid, "ih", "ch", false)
	// Pre-checkpoint D001 as processed with a sentinel value to prove it is not reprocessed.
	st.SetDoc("D001", state.StatusProcessed, state.DocResult{OldGoldDiscount: 9999, NewProductCode: "G001"}, "")
	if err := st.Save(statePath); err != nil {
		t.Fatal(err)
	}
	rep, err := Run(context.Background(), opts)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if rep.Summary.ProcessedCount != 2 {
		t.Fatalf("expected 2 processed, got %d", rep.Summary.ProcessedCount)
	}
	for i := range rep.Entries {
		if rep.Entries[i].DocID == "D001" && rep.Entries[i].OldGoldDiscount != 9999 {
			t.Fatalf("D001 should be preserved from checkpoint, got %v", rep.Entries[i].OldGoldDiscount)
		}
	}
}

func TestContextCancel(t *testing.T) {
	opts := setupScenario(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := Run(ctx, opts)
	if err == nil {
		t.Fatal("expected cancellation error")
	}
}

func TestConcurrentProcessing(t *testing.T) {
	opts := setupScenario(t)
	var docs []document.TradeInDocument
	for i := 0; i < 50; i++ {
		docs = append(docs, document.TradeInDocument{
			DocID: fmt.Sprintf("C%03d", i), StoreID: "S1", StoreName: "总店",
			OldGoldWeight: 5, Purity: "999", NewGoldPrice: 4000, LaborFee: 100,
			NewProductCode: "G001", TradeTime: time.Date(2026, 1, 15, 10, 0, 0, 0, time.UTC),
		})
	}
	db, _ := json.Marshal(docs)
	os.WriteFile(filepath.Join(opts.InputDir, "many.json"), db, 0o644)
	opts.Workers = 8
	rep, err := Run(context.Background(), opts)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if rep.Summary.ProcessedCount != 52 {
		t.Fatalf("expected 52 processed, got %d", rep.Summary.ProcessedCount)
	}
}
