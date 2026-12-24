// Package cycle implements the "cycle" display mode — a configurable meta-mode
// that auto-rotates through a subset of display modes on one or more regions.
package cycle

import (
	"sync"
	"time"

	hostport "github.com/databeast/cyberhud/runtime"
)

const (
	// ModeID is the catalog identifier for the cycle mode.
	ModeID = "cycle"

	// DefaultInterval is the time between automatic mode switches.
	DefaultInterval = 30 * time.Second

	// MinInterval is the minimum allowed cycling interval to prevent display thrashing.
	MinInterval = 5 * time.Second

	// MaxInterval is the maximum allowed cycling interval.
	MaxInterval = 10 * time.Minute

	// maxRegions is the maximum number of region entries allowed in policy.
	maxRegions = 16

	// maxScenes is the maximum number of user-defined scenes.
	maxScenes = 32
)

// Policy holds configurable parameters for the cycle mode.
type Policy struct {
	Interval time.Duration // time between mode switches (clamped: 5s–10m, default 30s)
	Modes    []string      // ordered list of mode IDs to cycle (empty = all on region)
	Regions  []int         // other region indices to cycle along with the region cycle runs on (always cycled)
	Scene    string        // name of the active scene; empty = the default set (Modes, Interval)
	Scenes   []Scene       // user-defined cycle sets, in the order next_scene steps through them
}

// normalizeInterval clamps d to [MinInterval, MaxInterval] and defaults to
// DefaultInterval when d is zero or negative.
func normalizeInterval(d time.Duration) time.Duration {
	if d <= 0 {
		return DefaultInterval
	}
	if d < MinInterval {
		return MinInterval
	}
	if d > MaxInterval {
		return MaxInterval
	}
	return d
}

// dedup removes duplicate strings from s, preserving first-occurrence order.
func dedup(s []string) []string {
	if len(s) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(s))
	out := make([]string, 0, len(s))
	for _, v := range s {
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}
	return out
}

// dedupInts removes duplicate integers from s, preserving first-occurrence order.
func dedupInts(s []int) []int {
	if len(s) == 0 {
		return nil
	}
	seen := make(map[int]struct{}, len(s))
	out := make([]int, 0, len(s))
	for _, v := range s {
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}
	return out
}

// Cycle is not a display mode in the usual sense: it draws a placeholder and
// moves the regions' real modes. It therefore breaks the usual shape of a mode
// on purpose. Its instance installs a modeapi.Sequencer on the region so the
// rotation outlives the instance (which the first switch of its own region
// deactivates), and that sequencer takes the cycle's actions before whichever
// mode it has put on the region.

// controlMu protects control.
var controlMu sync.RWMutex

// control moves the other regions' modes; nil until the display is bound.
var control hostport.ModeControl

// WireControl injects the display's mode control. The daemon calls it once
// the display is bound.
func WireControl(c hostport.ModeControl) {
	controlMu.Lock()
	defer controlMu.Unlock()
	control = c
}

func getControl() hostport.ModeControl {
	controlMu.RLock()
	defer controlMu.RUnlock()
	return control
}
