package inventory

// Product is an inventory catalog entry.
type Product struct {
	Code      string  `json:"code"`
	Name      string  `json:"name"`
	Weight    float64 `json:"weight"`
	BasePrice float64 `json:"base_price"`
}

// Match is the result of a product code lookup.
type Match struct {
	Found   bool
	Product Product
}

// Catalog indexes products by code for fast matching.
type Catalog struct {
	products map[string]Product
}

// NewCatalog builds a catalog from a product list.
func NewCatalog(products []Product) *Catalog {
	c := &Catalog{products: make(map[string]Product, len(products))}
	for _, p := range products {
		c.products[p.Code] = p
	}
	return c
}

// MatchNew looks up the new product by code.
func (c *Catalog) MatchNew(code string) Match {
	p, ok := c.products[code]
	return Match{Found: ok, Product: p}
}

// MatchOld looks up the old product by code. An empty code is allowed
// (old product code is optional) and returns Found=true with a zero Product.
func (c *Catalog) MatchOld(code string) Match {
	if code == "" {
		return Match{Found: true}
	}
	p, ok := c.products[code]
	return Match{Found: ok, Product: p}
}

// Size returns the number of products in the catalog.
func (c *Catalog) Size() int { return len(c.products) }
