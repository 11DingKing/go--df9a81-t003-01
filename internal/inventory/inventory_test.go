package inventory

import "testing"

func TestMatchNew(t *testing.T) {
	c := NewCatalog([]Product{{Code: "G1", Name: "项链", Weight: 10, BasePrice: 5000}})
	m := c.MatchNew("G1")
	if !m.Found || m.Product.Name != "项链" {
		t.Fatalf("expected match: %+v", m)
	}
	if c.MatchNew("ZZ").Found {
		t.Fatal("expected miss for unknown code")
	}
}

func TestMatchOldOptional(t *testing.T) {
	c := NewCatalog(nil)
	if m := c.MatchOld(""); !m.Found {
		t.Fatal("empty old code should be allowed")
	}
	if m := c.MatchOld("ZZ"); m.Found {
		t.Fatal("non-empty unknown old code should miss")
	}
}
