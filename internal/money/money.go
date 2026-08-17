package money

import (
	"fmt"
	"math"
)

// Round2 rounds a value to 2 decimal places (cents), half away from zero.
func Round2(x float64) float64 {
	return math.Round(x*100) / 100
}

// Format renders a money value as a string with exactly 2 decimal places.
func Format(x float64) string {
	return fmt.Sprintf("%.2f", Round2(x))
}
