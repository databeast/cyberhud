package region

import (
	"time"

	"github.com/databeast/cyberhud/display/modeapi"
)

// TickRateResolver is the RenderLoop-layer interface that determines the render
// tick interval for a Region based on its current display mode and mode policy.
type TickRateResolver interface {
	// TickInterval returns the appropriate tick duration for the mode identified
	// by modeID. The returned duration controls how often the Region is rendered
	// when per-region deadline scheduling is active.
	TickInterval(modeID string) time.Duration
}

// DefaultTickRateResolver resolves tick intervals from the modes' registered
// providers; see [modeapi.TickInterval].
type DefaultTickRateResolver struct{}

// TickInterval returns [modeapi.TickInterval] for modeID.
func (d *DefaultTickRateResolver) TickInterval(modeID string) time.Duration {
	return modeapi.TickInterval(modeID)
}
