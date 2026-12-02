package cycle

import (
	"time"

	displaymodes "github.com/databeast/cyberhud/display/modes"
	"github.com/databeast/cyberhud/display/region"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/runtime/action"
)

func init() {
	displaymodes.RegisterFactory("cycle", newInstance)
}

// cycleInstance implements displaymodes.ModeInstance for the cycle mode.
//
// Cycling is a deadline checked on render, not a background timer. Each
// BuildView compares the region clock against the last advance and, once the
// policy interval has elapsed, advances the target regions. Reading the region
// clock is what lets a snapshot drive cycling by stepping time, and keeps the
// sequencer on the same clock as everything else the region shows. The cost
// is resolution: a switch lands on the cycle region's next render, which at
// the default tick is within a second, far finer than any cycle interval.
type cycleInstance struct {
	displaymodes.RegionClock

	lastAdvance time.Time
	activateIdx int // region index that activated this instance (defaults to 0)
}

func newInstance() displaymodes.ModeInstance {
	return &cycleInstance{activateIdx: 0}
}

func (i *cycleInstance) ID() string { return ModeID }

// Activate starts the interval from this instant.
func (i *cycleInstance) Activate() {
	i.lastAdvance = i.Clock().Now()
}

// Deactivate has nothing to stop: there is no background sequencer.
func (i *cycleInstance) Deactivate() {}

// tick advances the target regions when the policy interval has elapsed since
// the last advance. Policy is re-read every call, so interval, region and mode
// list edits take effect on the next check.
func (i *cycleInstance) tick() {
	p := GetPolicy()
	interval := normalizeInterval(p.Interval)
	now := i.Clock().Now()
	if now.Sub(i.lastAdvance) < interval {
		return
	}
	// Restart the interval from now rather than adding interval to the last
	// deadline: after a long stall that would fire a burst of catch-up
	// advances, flicking through several modes at once.
	i.lastAdvance = now

	state := getGlobalModeState()
	if state == nil {
		return
	}

	// Determine regions to cycle.
	regions := p.Regions
	if len(regions) == 0 {
		regions = []int{i.activateIdx}
	}

	// Advance each region, skipping "cycle" itself.
	for _, idx := range regions {
		advanceSkippingSelf(idx, state, p.Modes)
	}
}

func (i *cycleInstance) ActionHandler() action.Handler { return Handler{} }

// Handler is the action handler for the cycle mode (no-op).
type Handler struct{}

// HandleAction is a no-op for the cycle mode.
func (Handler) HandleAction(act action.Action, cursor, itemCount int) action.Result {
	return action.Result{}
}

// BuildView checks the cycle deadline, then returns a static placeholder.
func (i *cycleInstance) BuildView() style.ViewData {
	i.tick()
	return style.ViewData{
		Items: []string{"Cycling modes..."},
	}
}

// RenderCacheKey returns a stable cache key since cycle mode content doesn't change.
func (i *cycleInstance) RenderCacheKey() uint32 {
	return region.CalcRegionCacheKey("cycle")
}
