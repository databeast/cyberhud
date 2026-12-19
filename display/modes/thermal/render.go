package thermal

import (
	"github.com/databeast/cyberhud/display/modes/modekit"
	"github.com/databeast/cyberhud/display/modes/thermal/source"
	"github.com/databeast/cyberhud/display/style"

	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
)

// buildView constructs a full style.ViewData for the thermal mode, using the current
// policy and the provided TextHints for adaptive layout.
func buildView(hints textlayout.TextHints) style.ViewData {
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

	// Dispatch to style-specific renderer.
	// Font selection is handled by the registry's tier-based resolution
	// (configured as spleen/TierNormal for thermal). We pass hints as-is.
	//
	// Adaptive layout: on space-constrained panels, auto-select minimal style
	// and suppress chrome (title/hint) to maximize useful content rows.
	rowsCtx := style.NewStyleContext(hints, style.NoDecor())
	totalRows := rowsCtx.Layout(0).MaxVisibleRows(rowsCtx.Metrics(tiercatalog.TierNormal))
	if totalRows <= 3 {
		pol.Substyle = "minimal"
	}

	// Registry-based dispatch: sub-style → alias → fitness.
	res := style.ResolveStyle(thermalRegistry, hints, "thermal", pol.Substyle)
	vd := res.Finish(res.Style.Build(source.ViewOf(snap, pol), res.Context(hints)))
	if vd.Text.OffsetY < 0 {
		vd.Text.OffsetY = 0
	}
	return vd
}
