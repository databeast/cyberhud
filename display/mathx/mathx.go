// Package mathx holds the small numeric helpers the display code shares.
package mathx

import "cmp"

// Clamp is v held within [lo, hi]: lo when v is below it, hi when v is above
// it. When lo is above hi, a v below lo is lo and any other v is hi.
func Clamp[T cmp.Ordered](v, lo, hi T) T {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
