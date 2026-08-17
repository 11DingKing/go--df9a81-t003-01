package ledger

import "github.com/goldtool/goldtool/internal/money"

// Entry is a single processed document's ledger entry.
type Entry struct {
	DocID           string  `json:"doc_id"`
	StoreID         string  `json:"store_id"`
	StoreName       string  `json:"store_name"`
	OldGoldWeight   float64 `json:"old_gold_weight"`
	Purity          string  `json:"purity"`
	OldGoldDiscount float64 `json:"old_gold_discount"`
	NewProductCode  string  `json:"new_product_code"`
	NewProductPrice float64 `json:"new_product_price"`
	LaborFee        float64 `json:"labor_fee"`
	ExchangeDiff    float64 `json:"exchange_diff"`
	VAT             float64 `json:"vat"`
	Surtax          float64 `json:"surtax"`
	Consumption     float64 `json:"consumption"`
	TotalTax        float64 `json:"total_tax"`
	NetReceivable   float64 `json:"net_receivable"`
}

// StoreSummary aggregates entries for a single store.
type StoreSummary struct {
	StoreID       string  `json:"store_id"`
	StoreName     string  `json:"store_name"`
	DocumentCount int     `json:"document_count"`
	TotalWeight   float64 `json:"total_weight"`
	TotalDiscount float64 `json:"total_discount"`
	TotalNewPrice float64 `json:"total_new_price"`
	TotalLabor    float64 `json:"total_labor"`
	TotalDiff     float64 `json:"total_diff"`
	TotalTax      float64 `json:"total_tax"`
}

// BuildSummaries groups entries by store and computes totals.
func BuildSummaries(entries []Entry) []StoreSummary {
	byStore := make(map[string]*StoreSummary)
	var order []string
	for _, e := range entries {
		s, ok := byStore[e.StoreID]
		if !ok {
			s = &StoreSummary{StoreID: e.StoreID, StoreName: e.StoreName}
			byStore[e.StoreID] = s
			order = append(order, e.StoreID)
		}
		s.DocumentCount++
		s.TotalWeight = money.Round2(s.TotalWeight + e.OldGoldWeight)
		s.TotalDiscount = money.Round2(s.TotalDiscount + e.OldGoldDiscount)
		s.TotalNewPrice = money.Round2(s.TotalNewPrice + e.NewProductPrice)
		s.TotalLabor = money.Round2(s.TotalLabor + e.LaborFee)
		s.TotalDiff = money.Round2(s.TotalDiff + e.ExchangeDiff)
		s.TotalTax = money.Round2(s.TotalTax + e.TotalTax)
	}
	out := make([]StoreSummary, 0, len(order))
	for _, id := range order {
		out = append(out, *byStore[id])
	}
	return out
}
