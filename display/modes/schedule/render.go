package schedule

import (
	"time"

	"github.com/databeast/cyberhud/display/modes/schedule/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// BuildView resolves the schedule style for the panel and lets it place the
// current snapshot, stamped with the render instant so the active-event decision
// tracks the clock between fetches. All fetching and parsing lives in the source
// package; this only assembles the snapshot and dispatches through the registry.
func BuildView(now time.Time, hints textlayout.TextHints) style.ViewData {
	snap := source.SnapshotNow()
	snap.Now = now

	res := style.ResolveStyle(scheduleRegistry, hints, "schedule", "")
	return res.Finish(res.Style.Build(source.ViewOf(snap, PolicySnapshot()), res.Context(hints)))
}
