package thermal

import (
	"time"

	"github.com/databeast/cyberhud/display/modekit"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/thermal/source"

	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
)

// buildView constructs a full style.ViewData for the thermal mode, using the current
// policy and the provided TextHints for adaptive layout.
func buildView(hints textlayout.TextHints) style.ViewData {
	return buildViewAt(hints, time.Time{}, nil)
}

// buildViewAt is buildView at the frame instant now. With a spinner, a fast
// panel's fans are turned to the angles they have reached by now; without
// one, or on a slow panel, they are drawn at rest.
func buildViewAt(hints textlayout.TextHints, now time.Time, spin *spinner) style.ViewData {
	pol := GetPolicy()
	snap := source.CurrentSnapshot()
	// Handle empty snapshot: if the sampling loop is active, show a brief
	// "Sampling..." message instead of the misleading "No thermal sensors found".
	// On a system that genuinely has no thermal zones, the loop will also produce
	// an empty snapshot, but we distinguish via loopState: if the loop is running,
	// we just haven't gotten data yet.
	if len(snap.Zones) == 0 {
		// If the loop is active, this is a transient startup state — sample inline.
		if fresh, ok := source.SampleActive(); ok {
			snap = fresh
			// Fall through to normal rendering below.
		} else {
			return modekit.Message(style.NewStyleContext(hints, style.NoDecor()), "Sampling...")
		}
	}

	// Dispatch to the style-specific builder. The styles choose their own fonts
	// from the hints' tier catalog.
	//
	// Adaptive layout: on a panel with room for three rows or fewer, force the
	// minimal sub-style to maximize useful content rows.
	rowsCtx := style.NewStyleContext(hints, style.NoDecor())
	totalRows := rowsCtx.Layout(0).MaxVisibleRows(rowsCtx.Metrics(tiercatalog.TierNormal))
	if totalRows <= 3 && !wantsFanTick(pol.Substyle) {
		pol.Substyle = "minimal"
	}

	// Registry-based dispatch: sub-style → alias → fitness.
	res := style.ResolveStyle(thermalRegistry, hints, "thermal", pol.Substyle)
	view := source.ViewOf(snap, pol)
	if spin != nil && style.IsFastPanel(hints) {
		view.FanAngles = spin.advance(now, snap.Fans)
	}
	vd := res.Finish(res.Style.Build(view, res.Context(hints)))
	if vd.Text.OffsetY < 0 {
		vd.Text.OffsetY = 0
	}
	return vd
}
