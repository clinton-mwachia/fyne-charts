package helpers

import (
	"fmt"
	"math"
)

func FormatValue(amount int64) string {
	absAmount := math.Abs(float64(amount))

	switch {
	case absAmount >= 1_000_000_000_000:
		return fmt.Sprintf("%dT", amount/1_000_000_000_000)
	case absAmount >= 1_000_000_000:
		return fmt.Sprintf("%dB", amount/1_000_000_000)
	case absAmount >= 1_000_000:
		return fmt.Sprintf("%dM", amount/1_000_000)
	case absAmount >= 1_000:
		return fmt.Sprintf("%dK", amount/1_000)
	default:
		return fmt.Sprintf("%d", amount)
	}
}
