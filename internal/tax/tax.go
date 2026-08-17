package tax

import "github.com/goldtool/goldtool/internal/money"

// Input holds the values needed for tax assessment.
type Input struct {
	ExchangeDiff    float64
	NewProductPrice float64
	LaborFee        float64
	VATRate         float64
	SurtaxRate      float64
	ConsumptionRate float64
	PriceInclusive  bool
	TaxBase         string
}

// Result is the tax assessment breakdown.
type Result struct {
	TaxBase     float64
	VAT         float64
	Surtax      float64
	Consumption float64
	Total       float64
}

// Assess computes the tax amounts according to the configured policy.
func Assess(in Input) Result {
	base := in.ExchangeDiff
	if in.TaxBase == "newprice" {
		base = in.NewProductPrice
	}
	var vat float64
	if in.PriceInclusive {
		vat = base / (1 + in.VATRate) * in.VATRate
	} else {
		vat = base * in.VATRate
	}
	vat = money.Round2(vat)
	surtax := money.Round2(vat * in.SurtaxRate)
	consumption := money.Round2(base * in.ConsumptionRate)
	return Result{
		TaxBase:     money.Round2(base),
		VAT:         vat,
		Surtax:      surtax,
		Consumption: consumption,
		Total:       money.Round2(vat + surtax + consumption),
	}
}
