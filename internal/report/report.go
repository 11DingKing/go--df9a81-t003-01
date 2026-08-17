package report

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/goldtool/goldtool/internal/ledger"
	"github.com/goldtool/goldtool/internal/money"
	"github.com/goldtool/goldtool/internal/state"
)

// ManualItem is a document flagged for manual processing.
type ManualItem struct {
	DocID   string `json:"doc_id"`
	StoreID string `json:"store_id"`
	Reason  string `json:"reason"`
}

// Summary is the batch-level summary.
type Summary struct {
	BatchID              string  `json:"batch_id"`
	DryRun               bool    `json:"dry_run"`
	TotalDocuments       int     `json:"total_documents"`
	ProcessedCount       int     `json:"processed_count"`
	ManualCount          int     `json:"manual_count"`
	ErrorCount           int     `json:"error_count"`
	TotalOldGoldWeight   float64 `json:"total_old_gold_weight"`
	TotalOldGoldDiscount float64 `json:"total_old_gold_discount"`
	TotalExchangeDiff    float64 `json:"total_exchange_diff"`
	TotalVAT             float64 `json:"total_vat"`
	TotalSurtax          float64 `json:"total_surtax"`
	TotalConsumption     float64 `json:"total_consumption"`
	TotalTax             float64 `json:"total_tax"`
}

// Report is the final compliance and reconciliation report.
type Report struct {
	GeneratedAt    string                 `json:"generated_at"`
	Summary        Summary                `json:"summary"`
	StoreSummaries []ledger.StoreSummary  `json:"store_summaries"`
	Entries        []ledger.Entry         `json:"entries"`
	ManualItems    []ManualItem           `json:"manual_items"`
	AuditLog       []state.OperationEntry `json:"audit_log"`
}

// Build constructs a report from processed data.
func Build(batchID string, dryRun bool, entries []ledger.Entry, manualItems []ManualItem, auditLog []state.OperationEntry, totalDocs, errorCount int) *Report {
	summaries := ledger.BuildSummaries(entries)
	s := Summary{
		BatchID:        batchID,
		DryRun:         dryRun,
		TotalDocuments: totalDocs,
		ProcessedCount: len(entries),
		ManualCount:    len(manualItems),
		ErrorCount:     errorCount,
	}
	for _, e := range entries {
		s.TotalOldGoldWeight = money.Round2(s.TotalOldGoldWeight + e.OldGoldWeight)
		s.TotalOldGoldDiscount = money.Round2(s.TotalOldGoldDiscount + e.OldGoldDiscount)
		s.TotalExchangeDiff = money.Round2(s.TotalExchangeDiff + e.ExchangeDiff)
		s.TotalVAT = money.Round2(s.TotalVAT + e.VAT)
		s.TotalSurtax = money.Round2(s.TotalSurtax + e.Surtax)
		s.TotalConsumption = money.Round2(s.TotalConsumption + e.Consumption)
		s.TotalTax = money.Round2(s.TotalTax + e.TotalTax)
	}
	return &Report{
		GeneratedAt:    time.Now().UTC().Format(time.RFC3339),
		Summary:        s,
		StoreSummaries: summaries,
		Entries:        entries,
		ManualItems:    manualItems,
		AuditLog:       auditLog,
	}
}

// Write writes all report artifacts to outDir.
func (r *Report) Write(outDir string) error {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}
	if err := r.writeJSON(filepath.Join(outDir, "compliance_report.json")); err != nil {
		return fmt.Errorf("write compliance report: %w", err)
	}
	if err := r.writeReconciliationCSV(filepath.Join(outDir, "reconciliation.csv")); err != nil {
		return fmt.Errorf("write reconciliation: %w", err)
	}
	if err := r.writeStoreLedgerCSV(filepath.Join(outDir, "store_ledger.csv")); err != nil {
		return fmt.Errorf("write store ledger: %w", err)
	}
	if err := r.writeManualCSV(filepath.Join(outDir, "manual_items.csv")); err != nil {
		return fmt.Errorf("write manual items: %w", err)
	}
	return nil
}

func (r *Report) writeJSON(path string) error {
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

func (r *Report) writeReconciliationCSV(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	w := csv.NewWriter(f)
	defer w.Flush()
	defer f.Close()
	if err := w.Write([]string{"doc_id", "store_id", "store_name", "old_gold_weight", "purity", "old_gold_discount", "new_product_code", "new_product_price", "labor_fee", "exchange_diff", "vat", "surtax", "consumption", "total_tax", "net_receivable"}); err != nil {
		return err
	}
	entries := append([]ledger.Entry(nil), r.Entries...)
	sort.Slice(entries, func(i, j int) bool { return entries[i].DocID < entries[j].DocID })
	for _, e := range entries {
		if err := w.Write([]string{
			e.DocID, e.StoreID, e.StoreName,
			fmt.Sprintf("%.3f", e.OldGoldWeight),
			e.Purity,
			fmt.Sprintf("%.2f", e.OldGoldDiscount),
			e.NewProductCode,
			fmt.Sprintf("%.2f", e.NewProductPrice),
			fmt.Sprintf("%.2f", e.LaborFee),
			fmt.Sprintf("%.2f", e.ExchangeDiff),
			fmt.Sprintf("%.2f", e.VAT),
			fmt.Sprintf("%.2f", e.Surtax),
			fmt.Sprintf("%.2f", e.Consumption),
			fmt.Sprintf("%.2f", e.TotalTax),
			fmt.Sprintf("%.2f", e.NetReceivable),
		}); err != nil {
			return err
		}
	}
	return nil
}

func (r *Report) writeStoreLedgerCSV(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	w := csv.NewWriter(f)
	defer w.Flush()
	if err := w.Write([]string{"store_id", "store_name", "document_count", "total_weight", "total_discount", "total_new_price", "total_labor", "total_diff", "total_tax"}); err != nil {
		return err
	}
	sums := append([]ledger.StoreSummary(nil), r.StoreSummaries...)
	sort.Slice(sums, func(i, j int) bool { return sums[i].StoreID < sums[j].StoreID })
	for _, s := range sums {
		if err := w.Write([]string{
			s.StoreID, s.StoreName,
			fmt.Sprintf("%d", s.DocumentCount),
			fmt.Sprintf("%.3f", s.TotalWeight),
			fmt.Sprintf("%.2f", s.TotalDiscount),
			fmt.Sprintf("%.2f", s.TotalNewPrice),
			fmt.Sprintf("%.2f", s.TotalLabor),
			fmt.Sprintf("%.2f", s.TotalDiff),
			fmt.Sprintf("%.2f", s.TotalTax),
		}); err != nil {
			return err
		}
	}
	return nil
}

func (r *Report) writeManualCSV(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	w := csv.NewWriter(f)
	defer w.Flush()
	if err := w.Write([]string{"doc_id", "store_id", "reason"}); err != nil {
		return err
	}
	items := append([]ManualItem(nil), r.ManualItems...)
	sort.Slice(items, func(i, j int) bool { return items[i].DocID < items[j].DocID })
	for _, m := range items {
		if err := w.Write([]string{m.DocID, m.StoreID, m.Reason}); err != nil {
			return err
		}
	}
	return nil
}
