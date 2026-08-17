package document

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// TradeInDocument represents a single trade-in transaction record.
type TradeInDocument struct {
	DocID          string    `json:"doc_id"`
	StoreID        string    `json:"store_id"`
	StoreName      string    `json:"store_name"`
	OldGoldWeight  float64   `json:"old_gold_weight"`
	Purity         string    `json:"purity"`
	NewGoldPrice   float64   `json:"new_gold_price"`
	LaborFee       float64   `json:"labor_fee"`
	NewProductCode string    `json:"new_product_code"`
	OldProductCode string    `json:"old_product_code,omitempty"`
	TradeTime      time.Time `json:"trade_time"`
}

// Validate checks a single document for structural completeness.
func (d TradeInDocument) Validate() error {
	if d.DocID == "" {
		return fmt.Errorf("doc_id is required")
	}
	if d.StoreID == "" {
		return fmt.Errorf("store_id is required for %s", d.DocID)
	}
	if d.OldGoldWeight <= 0 {
		return fmt.Errorf("old_gold_weight must be positive for %s", d.DocID)
	}
	if d.Purity == "" {
		return fmt.Errorf("purity is required for %s", d.DocID)
	}
	if d.NewProductCode == "" {
		return fmt.Errorf("new_product_code is required for %s", d.DocID)
	}
	if d.TradeTime.IsZero() {
		return fmt.Errorf("trade_time is required for %s", d.DocID)
	}
	return nil
}

// LoadDir reads all JSON document files from a directory. Each file may
// contain a single document or an array of documents. Results are sorted by
// DocID for deterministic processing order.
func LoadDir(dir string) ([]TradeInDocument, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read document dir: %w", err)
	}
	var docs []TradeInDocument
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", e.Name(), err)
		}
		var arr []TradeInDocument
		if err := json.Unmarshal(data, &arr); err == nil && arr != nil {
			docs = append(docs, arr...)
			continue
		}
		var single TradeInDocument
		if err := json.Unmarshal(data, &single); err != nil {
			return nil, fmt.Errorf("parse %s: %w", e.Name(), err)
		}
		docs = append(docs, single)
	}
	sort.Slice(docs, func(i, j int) bool { return docs[i].DocID < docs[j].DocID })
	return docs, nil
}

// ValidateAll validates every document and returns invalid IDs plus the first error.
func ValidateAll(docs []TradeInDocument) (invalid []string, err error) {
	for _, d := range docs {
		if e := d.Validate(); e != nil {
			invalid = append(invalid, d.DocID)
			if err == nil {
				err = e
			}
		}
	}
	return invalid, err
}
