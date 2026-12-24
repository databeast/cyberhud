//go:build !linux

package gpio

// rp1 is nil: an RP1 is only reachable on Linux.
func rp1() *rp1Bank { return nil }
