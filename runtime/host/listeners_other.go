//go:build !linux

package host

// Listeners returns ErrNoSockets off Linux (no socket table is wired here).
func Listeners() ([]Listener, error) { return nil, ErrNoSockets }
