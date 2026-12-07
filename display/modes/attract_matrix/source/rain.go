package source

import (
	"time"

	"github.com/databeast/cyberhud/display/widgets/marquee"
)

// Rain is the per-instance animation state of one matrix rain effect: its
// column strips, its intensity cycle, and the current frame instant.
//
// It used to be package-level state, which every Region running the mode
// shared, so two regions advanced and rebuilt each other's rain. Each mode
// instance now owns one. The zero value is ready to use; the cycle starts at
// the first BeginFrame.
type Rain struct {
	// now is the current frame's instant on the region clock. frameNano is
	// the same instant in UnixNano, which column char sources read through a
	// pointer to decide when a cell mutates.
	now       time.Time
	frameNano int64

	cycleStart time.Time

	strips         []*marquee.Strip
	stripColumnMap map[int]*marquee.Strip // colIdx → existing strip
	lastCacheKey   string
	firstBuildDone bool // tracks whether the initial staggered build has happened
}

// BeginFrame records the frame instant from the region clock. Call once at
// the start of every BuildView, before any other Rain method.
func (r *Rain) BeginFrame(now time.Time) {
	r.now = now
	r.frameNano = now.UnixNano()
	if r.cycleStart.IsZero() {
		r.cycleStart = now
	}
}
