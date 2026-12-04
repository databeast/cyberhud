//go:build !linux

package host

// ReadDisks returns an empty reading off Linux (no block-device counters are
// wired here).
func ReadDisks() DiskState { return DiskState{} }
