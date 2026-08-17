package pricing

import "testing"

func TestOldGoldDiscount(t *testing.T) {
	got := OldGoldDiscount(OldGoldInput{Weight: 10, PurityFactor: 0.99, Price: 500})
	if got != 4950 {
		t.Fatalf("expected 4950, got %v", got)
	}
	if OldGoldDiscount(OldGoldInput{Weight: 7.5, PurityFactor: 0.916, Price: 520}) <= 0 {
		t.Fatal("expected positive discount")
	}
}
