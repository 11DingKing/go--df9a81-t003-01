package money

import "testing"

func TestRound2(t *testing.T) {
	cases := []struct {
		in, want float64
	}{
		{2.346, 2.35},
		{2.344, 2.34},
		{0.1 + 0.2, 0.30},
		{4950, 4950},
		{-1.235, -1.24},
	}
	for _, c := range cases {
		if got := Round2(c.in); got != c.want {
			t.Errorf("Round2(%v) = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestFormat(t *testing.T) {
	if got := Format(3.5); got != "3.50" {
		t.Fatalf("Format(3.5) = %q, want %q", got, "3.50")
	}
}
