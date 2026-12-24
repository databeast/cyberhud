package users

import (
	"time"

	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/displaymodes/users/source"
)

// pageRower is a style whose rows page: it says how many a page holds for a
// view on a panel, 0 when it shows them all.
type pageRower interface {
	PageRows(v source.View, ctx style.StyleContext) int
}

// buildViewAt records the logins and logouts since the last frame, resolves
// the frame at now (the cells, the page to show and its fade), and hands the
// resolved view to the style that fits hints.
func buildViewAt(hints textlayout.TextHints, reading source.Reading, now time.Time, a *animator) style.ViewData {
	res := style.ResolveStyle(usersRegistry, hints, modeID, "")
	ctx := res.Context(hints).WithFrameTime(now)

	pol := policy.Get()
	fast := style.IsFastPanel(hints)
	o := frameOpts{Animate: fast, Dwell: pol.PageFor(fast), Effects: pol.Effects}

	a.observe(reading.Sessions, now)
	es := a.entries(reading.Sessions, now, o)
	v := source.View{Rows: a.rows(es, now, o), Empty: emptyWording(reading)}
	if r, ok := res.Style.(pageRower); ok {
		v.Page, v.PageFade = a.page(es, r.PageRows(v, ctx), now, o)
	}
	return res.Finish(res.Style.Build(v, ctx))
}

// emptyWording is what the panel says with no sessions to list: that there are
// none, or that the host has no way to say.
func emptyWording(r source.Reading) []string {
	if r.Err != nil && len(r.Sessions) == 0 {
		return source.EmptyNoSource
	}
	return source.EmptyNoSessions
}
