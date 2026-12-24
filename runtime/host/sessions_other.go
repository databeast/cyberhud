//go:build !linux

package host

// Sessions returns ErrNoSessions off Linux (no logind or utmp to read).
func Sessions() ([]Session, error) { return nil, ErrNoSessions }

// WatchSessions returns ErrNoSessions off Linux.
func WatchSessions(func()) (func(), error) { return nil, ErrNoSessions }
