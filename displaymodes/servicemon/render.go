package servicemon

import (
	"time"

	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/displaymodes/servicemon/source"
)

// pageRower is a style whose rows page: it says how many a page holds for a
// view on a panel, 0 when it shows them all.
type pageRower interface {
	PageRows(v source.View, ctx style.StyleContext) int
}

// buildViewAt records the changes of state since the last frame, resolves the
// frame at now (the cells, the page to show and its fade), and hands the
// resolved view to the style that fits hints.
func buildViewAt(hints textlayout.TextHints, reading source.Reading, now time.Time, a *animator) style.ViewData {
	res := style.ResolveStyle(servicemonRegistry, hints, modeID, "")
	ctx := res.Context(hints).WithFrameTime(now)

	pol := policy.Get()
	fast := style.IsFastPanel(hints)
	o := frameOpts{
		Animate: fast,
		Dwell:   pol.PageFor(fast),
		Effects: pol.Effects,
		Cells:   source.RowOpts{Proto: pol.ShowProto, Process: pol.ShowProcess},
	}

	v := source.View{Accent: pol.ColorAccent, Brackets: pol.Effects.Brackets(), Empty: source.EmptyNoPorts}
	switch {
	case unread(reading):
		v.Empty = source.EmptyNoSource
	default:
		sts := source.Order(source.Evaluate(pol.Specs(), reading.Listeners, source.Web{Port: reading.Web, LAN: reading.WebLAN}, pol.LoopbackUp), pol.Sort)
		a.observe(sts, now)
		v.Rows = a.rows(sts, now, o)
		if r, ok := res.Style.(pageRower); ok {
			keys := make([]string, len(v.Rows))
			for i, row := range v.Rows {
				keys[i] = row.Key
			}
			v.Page, v.PageFade = a.page(keys, r.PageRows(v, ctx), now, o)
		}
	}
	return res.Finish(res.Style.Build(v, ctx))
}

// unread reports whether the host has never given a reading: with no sockets to
// go by, every port would read as down, which says nothing true. A successful
// read always carries the web port, so a reading without one never succeeded.
func unread(r source.Reading) bool { return r.Err != nil && r.Web == 0 }
