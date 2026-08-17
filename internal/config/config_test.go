package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func writeTempConfig(t *testing.T, v any) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "config.json")
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, b, 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestLoadConfig(t *testing.T) {
	cfg := &Config{
		Price: PriceConfig{
			BenchmarkPrice: 500,
			Window: TimeWindow{
				Start: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
				End:   time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC),
			},
		},
		Purities:  []PurityFactor{{Code: "999", Label: "足金", Factor: 0.99}},
		Tax:       TaxConfig{VATRate: 0.13, SurtaxRate: 0.12, ConsumptionRate: 0.05, TaxBase: "difference"},
		Inventory: InventoryConfig{Products: []ProductEntry{{Code: "G001", Name: "项链", Weight: 10, BasePrice: 5000}}},
	}
	loaded, err := Load(writeTempConfig(t, cfg))
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	f, ok := loaded.PurityFactor("999")
	if !ok || f != 0.99 {
		t.Fatalf("unexpected purity factor %v %v", f, ok)
	}
	if !loaded.InWindow(time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)) {
		t.Fatal("expected time in window")
	}
}

func TestLoadConfigInvalid(t *testing.T) {
	cfg := &Config{Price: PriceConfig{BenchmarkPrice: 0}}
	if _, err := Load(writeTempConfig(t, cfg)); err == nil {
		t.Fatal("expected validation error for zero benchmark price")
	}
}

func TestPurityFactorLookup(t *testing.T) {
	c := &Config{Purities: []PurityFactor{{Code: "916", Factor: 0.91}}}
	if f, ok := c.PurityFactor("916"); !ok || f != 0.91 {
		t.Fatalf("got %v %v", f, ok)
	}
	if _, ok := c.PurityFactor("000"); ok {
		t.Fatal("expected lookup miss for unknown purity")
	}
}

func TestWindowValidation(t *testing.T) {
	c := &Config{
		Price: PriceConfig{
			BenchmarkPrice: 500,
			Window: TimeWindow{
				Start: time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC),
				End:   time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
			},
		},
	}
	if err := c.Validate(); err == nil {
		t.Fatal("expected error for inverted window")
	}
}
