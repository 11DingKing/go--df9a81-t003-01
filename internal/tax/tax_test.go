package tax

import "testing"

func TestTaxCalculation(t *testing.T) {
	r := Assess(Input{
		ExchangeDiff: 1000, NewProductPrice: 6000,
		VATRate: 0.13, SurtaxRate: 0.12, ConsumptionRate: 0.05,
		PriceInclusive: true, TaxBase: "difference",
	})
	if r.VAT != 115.04 {
		t.Fatalf("VAT: expected 115.04, got %v", r.VAT)
	}
	if r.Surtax != 13.80 {
		t.Fatalf("Surtax: expected 13.80, got %v", r.Surtax)
	}
	if r.Consumption != 50.00 {
		t.Fatalf("Consumption: expected 50.00, got %v", r.Consumption)
	}
	if r.Total != 178.84 {
		t.Fatalf("Total: expected 178.84, got %v", r.Total)
	}
}

func TestTaxEdgeCases(t *testing.T) {
	r := Assess(Input{
		ExchangeDiff: 1000, NewProductPrice: 6000,
		VATRate: 0.13, SurtaxRate: 0, ConsumptionRate: 0,
		PriceInclusive: false, TaxBase: "newprice",
	})
	if r.VAT != 780 {
		t.Fatalf("VAT: expected 780, got %v", r.VAT)
	}
	if r.Total != 780 {
		t.Fatalf("Total: expected 780, got %v", r.Total)
	}
}
