package reconcile

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"path/filepath"
	"runtime"
	"sort"
	"sync"

	"github.com/goldtool/goldtool/internal/config"
	"github.com/goldtool/goldtool/internal/document"
	"github.com/goldtool/goldtool/internal/inventory"
	"github.com/goldtool/goldtool/internal/ledger"
	"github.com/goldtool/goldtool/internal/money"
	"github.com/goldtool/goldtool/internal/pricing"
	"github.com/goldtool/goldtool/internal/report"
	"github.com/goldtool/goldtool/internal/state"
	"github.com/goldtool/goldtool/internal/tax"
)

// Mode controls how the engine runs.
type Mode string

const (
	ModeDryRun Mode = "dry-run"
	ModeReal   Mode = "real"
)

// Options configure an engine run.
type Options struct {
	InputDir   string
	ConfigPath string
	OutputDir  string
	StateDir   string
	Mode       Mode
	Workers    int
}

// PartialError summarizes a run in which some documents failed.
type PartialError struct {
	Errors []error
}

func (e *PartialError) Error() string {
	return fmt.Sprintf("reconciliation finished with %d document error(s)", len(e.Errors))
}

type processResult struct {
	docID  string
	status state.DocStatus
	result state.DocResult
	err    error
}

// Engine orchestrates the reconciliation pipeline.
type Engine struct {
	cfg       *config.Config
	catalog   *inventory.Catalog
	state     *state.BatchState
	statePath string
	opts      Options
}

// BatchID computes a deterministic batch identifier from documents, config and mode.
func BatchID(docs []document.TradeInDocument, cfg *config.Config, mode Mode) string {
	h := sha256.New()
	h.Write([]byte(hashDocs(docs)))
	h.Write([]byte(hashConfig(cfg)))
	h.Write([]byte(mode))
	return hex.EncodeToString(h.Sum(nil)[:8])
}

func hashDocs(docs []document.TradeInDocument) string {
	h := sha256.New()
	_ = json.NewEncoder(h).Encode(docs)
	return hex.EncodeToString(h.Sum(nil))
}

func hashConfig(cfg *config.Config) string {
	h := sha256.New()
	_ = json.NewEncoder(h).Encode(cfg)
	return hex.EncodeToString(h.Sum(nil))
}

// Run executes the reconciliation pipeline and returns the generated report.
func Run(ctx context.Context, opts Options) (*report.Report, error) {
	cfg, err := config.Load(opts.ConfigPath)
	if err != nil {
		return nil, err
	}
	docs, err := document.LoadDir(opts.InputDir)
	if err != nil {
		return nil, err
	}
	if len(docs) == 0 {
		return nil, fmt.Errorf("no documents found in %s", opts.InputDir)
	}
	bid := BatchID(docs, cfg, opts.Mode)
	statePath := filepath.Join(opts.StateDir, bid+".json")
	st, err := state.Load(statePath)
	if err != nil {
		return nil, err
	}
	catalog := inventory.NewCatalog(toProducts(cfg.Inventory.Products))
	if st == nil {
		st = state.New(bid, hashDocs(docs), hashConfig(cfg), opts.Mode == ModeDryRun)
	}
	if st.Status != state.BatchCompleted {
		eng := &Engine{cfg: cfg, catalog: catalog, state: st, statePath: statePath, opts: opts}
		if err := eng.process(ctx, docs); err != nil {
			if ctx.Err() != nil {
				return nil, err
			}
			rep := buildReport(st, docs, cfg)
			_ = writeOutputs(outDirFor(opts), rep)
			return rep, err
		}
		st.MarkComplete()
		if err := st.Save(statePath); err != nil {
			return nil, err
		}
	}
	rep := buildReport(st, docs, cfg)
	if err := writeOutputs(outDirFor(opts), rep); err != nil {
		return nil, err
	}
	return rep, nil
}

func (e *Engine) process(ctx context.Context, docs []document.TradeInDocument) error {
	allIDs := make([]string, len(docs))
	docMap := make(map[string]document.TradeInDocument, len(docs))
	for i, d := range docs {
		allIDs[i] = d.DocID
		docMap[d.DocID] = d
	}
	pendingIDs := e.state.PendingDocIDs(allIDs)

	workers := e.opts.Workers
	if workers <= 0 {
		workers = runtime.NumCPU()
	}
	if workers > len(pendingIDs) {
		workers = len(pendingIDs)
	}
	if workers < 1 {
		workers = 1
	}

	type job struct {
		doc document.TradeInDocument
	}
	jobs := make(chan job)
	results := make(chan processResult)

	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				if ctx.Err() != nil {
					continue
				}
				results <- e.processOne(j.doc)
			}
		}()
	}
	go func() {
		defer close(jobs)
		for _, id := range pendingIDs {
			select {
			case jobs <- job{doc: docMap[id]}:
			case <-ctx.Done():
				return
			}
		}
	}()
	go func() {
		wg.Wait()
		close(results)
	}()

	var errs []error
	for r := range results {
		if r.err != nil {
			e.state.SetDoc(r.docID, state.StatusError, state.DocResult{}, r.err.Error())
			e.state.Log(r.docID, "error", r.err.Error())
			errs = append(errs, r.err)
			continue
		}
		e.state.SetDoc(r.docID, r.status, r.result, "")
		action := "process"
		if r.status == state.StatusManual {
			action = "manual"
		}
		e.state.Log(r.docID, action, r.result.Reason)
		if err := e.state.Save(e.statePath); err != nil {
			return err
		}
	}
	if ctx.Err() != nil {
		_ = e.state.Save(e.statePath)
		return ctx.Err()
	}
	if len(errs) > 0 {
		_ = e.state.Save(e.statePath)
		return &PartialError{Errors: errs}
	}
	return nil
}

func (e *Engine) processOne(d document.TradeInDocument) processResult {
	if err := d.Validate(); err != nil {
		return processResult{docID: d.DocID, err: err}
	}
	if !e.cfg.InWindow(d.TradeTime) {
		return e.manual(d, "trade time outside gold price validity window")
	}
	factor, ok := e.cfg.PurityFactor(d.Purity)
	if !ok {
		return e.manual(d, fmt.Sprintf("purity %s not in allowed range", d.Purity))
	}
	nm := e.catalog.MatchNew(d.NewProductCode)
	if !nm.Found {
		return e.manual(d, fmt.Sprintf("new product code %s not in catalog", d.NewProductCode))
	}
	if om := e.catalog.MatchOld(d.OldProductCode); !om.Found {
		return e.manual(d, fmt.Sprintf("old product code %s not in catalog", d.OldProductCode))
	}
	discount := pricing.OldGoldDiscount(pricing.OldGoldInput{
		Weight:       d.OldGoldWeight,
		PurityFactor: factor,
		Price:        e.cfg.Price.BenchmarkPrice,
	})
	newPrice := d.NewGoldPrice
	exchangeDiff := money.Round2(newPrice - discount + d.LaborFee)
	tr := tax.Assess(tax.Input{
		ExchangeDiff:    exchangeDiff,
		NewProductPrice: newPrice,
		LaborFee:        d.LaborFee,
		VATRate:         e.cfg.Tax.VATRate,
		SurtaxRate:      e.cfg.Tax.SurtaxRate,
		ConsumptionRate: e.cfg.Tax.ConsumptionRate,
		PriceInclusive:  e.cfg.Tax.PriceInclusive,
		TaxBase:         e.cfg.Tax.TaxBase,
	})
	return processResult{
		docID:  d.DocID,
		status: state.StatusProcessed,
		result: state.DocResult{
			OldGoldDiscount: discount,
			NewProductCode:  nm.Product.Code,
			NewProductPrice: newPrice,
			ExchangeDiff:    exchangeDiff,
			VAT:             tr.VAT,
			Surtax:          tr.Surtax,
			Consumption:     tr.Consumption,
			TotalTax:        tr.Total,
		},
	}
}

func (e *Engine) manual(d document.TradeInDocument, reason string) processResult {
	return processResult{
		docID:  d.DocID,
		status: state.StatusManual,
		result: state.DocResult{Reason: reason},
	}
}

func buildReport(st *state.BatchState, docs []document.TradeInDocument, cfg *config.Config) *report.Report {
	docMap := make(map[string]document.TradeInDocument, len(docs))
	for _, d := range docs {
		docMap[d.DocID] = d
	}
	results := st.ProcessedResults()
	var processedIDs, manualIDs []string
	for id, ds := range results {
		switch ds.Status {
		case state.StatusProcessed:
			processedIDs = append(processedIDs, id)
		case state.StatusManual:
			manualIDs = append(manualIDs, id)
		}
	}
	sort.Strings(processedIDs)
	sort.Strings(manualIDs)

	entries := make([]ledger.Entry, 0, len(processedIDs))
	for _, id := range processedIDs {
		ds := results[id]
		d := docMap[id]
		entries = append(entries, ledger.Entry{
			DocID:           id,
			StoreID:         d.StoreID,
			StoreName:       d.StoreName,
			OldGoldWeight:   d.OldGoldWeight,
			Purity:          d.Purity,
			OldGoldDiscount: ds.Result.OldGoldDiscount,
			NewProductCode:  ds.Result.NewProductCode,
			NewProductPrice: ds.Result.NewProductPrice,
			LaborFee:        d.LaborFee,
			ExchangeDiff:    ds.Result.ExchangeDiff,
			VAT:             ds.Result.VAT,
			Surtax:          ds.Result.Surtax,
			Consumption:     ds.Result.Consumption,
			TotalTax:        ds.Result.TotalTax,
			NetReceivable:   ds.Result.ExchangeDiff,
		})
	}
	manualItems := make([]report.ManualItem, 0, len(manualIDs))
	for _, id := range manualIDs {
		ds := results[id]
		d := docMap[id]
		manualItems = append(manualItems, report.ManualItem{
			DocID:   id,
			StoreID: d.StoreID,
			Reason:  ds.Result.Reason,
		})
	}
	_, _, errored := st.Counts()
	return report.Build(st.BatchID, st.DryRun, entries, manualItems, st.AuditLog(), len(docs), errored)
}

func outDirFor(opts Options) string {
	if opts.Mode == ModeDryRun {
		return filepath.Join(opts.OutputDir, "preview")
	}
	return opts.OutputDir
}

func writeOutputs(dir string, rep *report.Report) error {
	return rep.Write(dir)
}

func toProducts(ps []config.ProductEntry) []inventory.Product {
	out := make([]inventory.Product, len(ps))
	for i, p := range ps {
		out[i] = inventory.Product{Code: p.Code, Name: p.Name, Weight: p.Weight, BasePrice: p.BasePrice}
	}
	return out
}
