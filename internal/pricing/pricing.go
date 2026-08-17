package pricing

import "github.com/goldtool/goldtool/internal/money"

// OldGoldInput holds the inputs for old-gold discount valuation.
type OldGoldInput struct {
	Weight       float64
	PurityFactor float64
	Price        float64
}

// OldGoldDiscount computes the discount value of old gold:
// value = weight x purity factor x benchmark price, rounded to cents.
func OldGoldDiscount(in OldGoldInput) float64 {
	return money.Round2(in.Weight * in.PurityFactor * in.Price)
}
