package region

import (
	"time"

	"github.com/databeast/cyberhud/display/modeapi"
)

// TickRateResolver is the RenderLoop-layer interface that determines the render
// tick interval for a Region based on its current display mode, mode policy,
// and panel.
type TickRateResolver interface {
	// TickInterval returns the appropriate tick duration for the mode identified
	// by modeID on a region whose panel refreshes fast (fast) or slowly. The
	// returned duration controls how often the Region is rendered when
	// per-region deadline scheduling is active.
	TickInterval(modeID string, fast bool) time.Duration
}

// DefaultTickRateResolver resolves tick intervals from the modes' registered
// providers and the framework's tick floors; see [modeapi.TickInterval].
type DefaultTickRateResolver struct{}

// TickInterval returns [modeapi.TickInterval] for modeID on a fast or slow
// panel.
func (d *DefaultTickRateResolver) TickInterval(modeID string, fast bool) time.Duration {
	return modeapi.TickInterval(modeID, fast)
}

// fastPanel reports whether r's panel refreshes fast enough to animate.
func fastPanel(r *Region) bool { return r.TextHints().Capability.Fast() }
