// Package attribution turns cluster-level spend into per-namespace estimates.
package attribution

import "github.com/shopspring/decimal"

// OverheadBucket receives the portion of cost that cannot be attributed to a
// namespace (control plane, system components, rounding).
const OverheadBucket = "cluster-overhead"

// Allocate splits total proportionally by the supplied weights. The allocated
// shares plus OverheadBucket always equal total exactly.
func Allocate(total decimal.Decimal, weights map[string]float64) map[string]decimal.Decimal {
	out := make(map[string]decimal.Decimal, len(weights)+1)

	var sum float64
	for _, w := range weights {
		if w > 0 {
			sum += w
		}
	}
	if sum == 0 {
		out[OverheadBucket] = total
		return out
	}

	allocated := decimal.Zero
	for name, w := range weights {
		if w <= 0 {
			continue
		}
		share := total.Mul(decimal.NewFromFloat(w / sum)).Round(6)
		out[name] = share
		allocated = allocated.Add(share)
	}
	out[OverheadBucket] = total.Sub(allocated)
	return out
}
