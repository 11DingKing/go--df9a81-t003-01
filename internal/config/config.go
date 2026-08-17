package config

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

// TimeWindow defines the validity window for the benchmark gold price.
type TimeWindow struct {
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
}

// PurityFactor maps a fineness/purity code to a discount coefficient.
type PurityFactor struct {
	Code   string  `json:"code"`
	Label  string  `json:"label"`
	Factor float64 `json:"factor"`
}

// PriceConfig holds the benchmark gold price and its validity window.
type PriceConfig struct {
	BenchmarkPrice float64    `json:"benchmark_price"`
	Window         TimeWindow `json:"window"`
}

// TaxConfig holds the tax-policy parameters used for assessment.
type TaxConfig struct {
	VATRate         float64 `json:"vat_rate"`
	PriceInclusive  bool    `json:"price_inclusive"`
	SurtaxRate      float64 `json:"surtax_rate"`
	ConsumptionRate float64 `json:"consumption_rate"`
	TaxBase         string  `json:"tax_base"`
}

// ProductEntry is an inventory catalog entry declared in configuration.
type ProductEntry struct {
	Code      string  `json:"code"`
	Name      string  `json:"name"`
	Weight    float64 `json:"weight"`
	BasePrice float64 `json:"base_price"`
}

// InventoryConfig holds the inventory catalog.
type InventoryConfig struct {
	Products []ProductEntry `json:"products"`
}

// Config is the root configuration for a reconciliation run.
type Config struct {
	Price     PriceConfig     `json:"price"`
	Purities  []PurityFactor  `json:"purities"`
	Tax       TaxConfig       `json:"tax"`
	Inventory InventoryConfig `json:"inventory"`
}

// Load reads and validates a configuration from a JSON file.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}
	var c Config
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	if err := c.Validate(); err != nil {
		return nil, err
	}
	return &c, nil
}

// Validate checks the configuration for correctness.
func (c *Config) Validate() error {
	if c.Price.BenchmarkPrice <= 0 {
		return fmt.Errorf("price.benchmark_price must be positive")
	}
	if c.Price.Window.Start.IsZero() || c.Price.Window.End.IsZero() {
		return fmt.Errorf("price.window start and end are required")
	}
	if !c.Price.Window.End.After(c.Price.Window.Start) {
		return fmt.Errorf("price.window end must be after start")
	}
	if len(c.Purities) == 0 {
		return fmt.Errorf("at least one purity factor is required")
	}
	seen := make(map[string]bool)
	for _, p := range c.Purities {
		if p.Code == "" {
			return fmt.Errorf("purity code is required")
		}
		if p.Factor <= 0 || p.Factor > 1 {
			return fmt.Errorf("purity factor for %s must be in (0,1]", p.Code)
		}
		if seen[p.Code] {
			return fmt.Errorf("duplicate purity code %s", p.Code)
		}
		seen[p.Code] = true
	}
	if c.Tax.VATRate < 0 || c.Tax.VATRate > 1 {
		return fmt.Errorf("tax.vat_rate must be in [0,1]")
	}
	if c.Tax.SurtaxRate < 0 || c.Tax.SurtaxRate > 1 {
		return fmt.Errorf("tax.surtax_rate must be in [0,1]")
	}
	if c.Tax.ConsumptionRate < 0 || c.Tax.ConsumptionRate > 1 {
		return fmt.Errorf("tax.consumption_rate must be in [0,1]")
	}
	if c.Tax.TaxBase != "difference" && c.Tax.TaxBase != "newprice" {
		return fmt.Errorf("tax.tax_base must be 'difference' or 'newprice'")
	}
	return nil
}

// PurityFactor looks up the discount factor for a purity code.
func (c *Config) PurityFactor(code string) (float64, bool) {
	for _, p := range c.Purities {
		if p.Code == code {
			return p.Factor, true
		}
	}
	return 0, false
}

// Product looks up an inventory product by code.
func (c *Config) Product(code string) (ProductEntry, bool) {
	for _, p := range c.Inventory.Products {
		if p.Code == code {
			return p, true
		}
	}
	return ProductEntry{}, false
}

// InWindow reports whether the given time falls within the validity window.
func (c *Config) InWindow(t time.Time) bool {
	return !t.Before(c.Price.Window.Start) && !t.After(c.Price.Window.End)
}
