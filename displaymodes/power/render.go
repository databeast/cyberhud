package power

import (
	"time"

	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/displaymodes/power/source"
)

// BuildView renders the settled, unanimated frame for the panel in hints from
// the latest snapshot the background sampler produced, for callers outside a
// region.
func BuildView(hints textlayout.TextHints) style.ViewData {
	return buildViewFrom(hints, source.Latest(), GetPolicy(), time.Time{}, &animator{})
}

// buildViewFrom resolves the style for the panel, resolves the snapshot into
// the view of that style's sub-style, animates it at the frame instant now,
// and builds it. Rendering never samples. A slow panel, or a zero now, gets
// the settled frame.
func buildViewFrom(hints textlayout.TextHints, snap source.Snapshot, pol Policy, now time.Time, a *animator) style.ViewData {
	fast := style.IsFastPanel(hints)
	if !fast {
		now = time.Time{}
	}
	res := style.ResolveStyle(powerRegistry, hints, "power", pol.Substyle)
	view := source.ViewFor(res.Style.ID().Sub, snap, pol)
	a.apply(&view, snap, now, fast)
	return res.Finish(res.Style.Build(view, res.Context(hints).WithFrameTime(now)))
}
