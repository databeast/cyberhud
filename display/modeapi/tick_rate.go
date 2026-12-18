package modeapi

import (
	"sync"
	"time"
)

// TickRateProvider is implemented by display modes that need a custom render
// interval. Modes register one with [RegisterTickRate] during package init.
type TickRateProvider interface {
	// PreferredTickInterval returns the mode's desired tick duration.
	// [TickInterval] clamps it to [MinTickInterval, MaxTickInterval].
	PreferredTickInterval() time.Duration
}

const (
	// DefaultTickInterval is the interval of a mode with no provider.
	DefaultTickInterval = 1000 * time.Millisecond
	// MinTickInterval is the shortest interval a provider can get.
	MinTickInterval = 1 * time.Millisecond
	// MaxTickInterval is the longest interval a provider can get.
	MaxTickInterval = 10000 * time.Millisecond
)

var (
	providersMu sync.RWMutex
	providers   = map[string]TickRateProvider{}
)

// RegisterTickRate registers p as the tick rate provider of the mode with the
// given ID. An empty ID or a nil provider is ignored.
func RegisterTickRate(modeID string, p TickRateProvider) {
	if modeID == "" || p == nil {
		return
	}
	providersMu.Lock()
	defer providersMu.Unlock()
	providers[modeID] = p
}

// HasTickRate reports whether a provider is registered for modeID.
func HasTickRate(modeID string) bool {
	providersMu.RLock()
	defer providersMu.RUnlock()
	_, ok := providers[modeID]
	return ok
}

// TickInterval returns the render interval of the mode with the given ID: its
// provider's preferred interval clamped to [MinTickInterval, MaxTickInterval]
// (so zero and negative answers get the minimum, not the default), or
// DefaultTickInterval when it has no provider.
func TickInterval(modeID string) time.Duration {
	providersMu.RLock()
	p, ok := providers[modeID]
	providersMu.RUnlock()
	if !ok {
		return DefaultTickInterval
	}
	return ClampTickInterval(p.PreferredTickInterval())
}

// ClampTickInterval restricts d to [MinTickInterval, MaxTickInterval].
func ClampTickInterval(d time.Duration) time.Duration {
	if d < MinTickInterval {
		return MinTickInterval
	}
	if d > MaxTickInterval {
		return MaxTickInterval
	}
	return d
}
