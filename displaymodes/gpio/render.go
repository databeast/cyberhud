package gpio

import (
	"time"

	"github.com/databeast/cyberhud/display/modekit"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/displaymodes/gpio/source"
	"github.com/databeast/cyberhud/displaymodes/gpio/styles"
	gpiomgr "github.com/databeast/cyberhud/hardware/gpio"
)

// pageRower is a style whose list pages: it says how many rows a page holds
// on a panel, 0 when it shows every function at once.
type pageRower interface {
	PageRows(ctx style.StyleContext) int
}

// BuildView constructs a full style.ViewData for the GPIO mode, using the
// current policy and the provided TextHints for adaptive layout.
// The warnings parameter carries hardware pin notices; with no pins, the first
// warning is shown in place of "GPIO unavailable".
//
// Dispatch flow: style.ResolveStyle picks the style that fits the region
// (sub-style, panel alias, then fitness) → Build(snapshot, ctx).
// source.SnapshotOf resolves the policy's colors into the snapshot, so styles
// never read it. The "buses" and "panel" sub-styles' rows are built here
// (source.BusRows, source.PanelRows, from the panel's own pins in panel) only
// when that style is the one drawn. When the style's rows are more than the
// panel holds, pager picks the page shown at now (nil shows the first page).
func BuildView(pins, panel []gpiomgr.PinState, hints textlayout.TextHints, warnings []string, pager *source.Pager, now time.Time) style.ViewData {
	if len(pins) == 0 {
		msg := "GPIO unavailable"
		if len(warnings) > 0 && warnings[0] != "" {
			msg = warnings[0]
		}
		return modekit.Message(style.NewStyleContext(hints, style.NoDecor()), msg)
	}

	pol := GetPolicy()
	res := style.ResolveStyle(gpioRegistry, hints, "gpio", pol.Substyle)
	ctx := res.Context(hints)
	snap := source.SnapshotOf(pins, pol)
	perPage := 0
	if r, ok := res.Style.(pageRower); ok {
		perPage = r.PageRows(ctx)
	}
	if pager == nil {
		pager = &source.Pager{}
	}
	if sub := res.Style.ID().Sub; sub == styles.SubBuses || sub == styles.SubPanel {
		var rows []source.TextRow
		if sub == styles.SubPanel {
			rows = source.PanelRows(source.PanelPins, panel, pins)
		} else {
			rows = source.BusRows(pins)
		}
		items := make([]source.Item, len(rows))
		for i, r := range rows {
			items[i] = r.Item
		}
		snap.Page, snap.Pages = pager.Turn(items, perPage, now, pol.Dwell)
		snap.Rows = source.PageOf(rows, snap.Page, perPage)
	} else {
		items := make([]source.Item, len(snap.Functions))
		for i, f := range snap.Functions {
			items[i] = f.Item()
		}
		snap.Page, snap.Pages = pager.Turn(items, perPage, now, pol.Dwell)
		snap.Functions = source.PageOf(snap.Functions, snap.Page, perPage)
	}
	return res.Finish(res.Style.Build(snap, ctx))
}
