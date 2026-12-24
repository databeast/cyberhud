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

// TickFloor is a framework feature's render interval need for a mode on a
// region whose panel refreshes fast (fast) or slowly: the longest interval it
// can animate at, or zero when it needs nothing. A feature that only animates
// on fast panels returns zero for a slow one. A mode renders at least as often
// as every floor asks.
type TickFloor func(modeID string, fast bool) time.Duration

var (
	floorsMu sync.RWMutex
	floors   []TickFloor
)

// RegisterTickFloor adds a framework feature's render interval need, which
// applies to every mode. A feature that animates over any mode (the selection
// highlight) registers one, so a mode that never asked for a fast tick still
// renders often enough to show it. A nil floor is ignored.
func RegisterTickFloor(f TickFloor) {
	if f == nil {
		return
	}
	floorsMu.Lock()
	defer floorsMu.Unlock()
	floors = append(floors, f)
}

// TickInterval returns the render interval of the mode with the given ID on a
// region whose panel refreshes fast or slowly: its provider's preferred
// interval clamped to [MinTickInterval, MaxTickInterval] (so zero and negative
// answers get the minimum, not the default), or DefaultTickInterval when it
// has no provider, shortened to the shortest registered tick floor that asks
// for one.
func TickInterval(modeID string, fast bool) time.Duration {
	providersMu.RLock()
	p, ok := providers[modeID]
	providersMu.RUnlock()
	d := DefaultTickInterval
	if ok {
		d = ClampTickInterval(p.PreferredTickInterval())
	}
	floorsMu.RLock()
	defer floorsMu.RUnlock()
	for _, f := range floors {
		if need := f(modeID, fast); need > 0 && need < d {
			d = ClampTickInterval(need)
		}
	}
	return d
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
