package dashboard

import (
	"time"

	"github.com/databeast/cyberhud/display/modes/dashboard/source"
	"github.com/databeast/cyberhud/display/modes/modekit"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// buildContent gathers the content BuildView renders. Tests replace it with
// fixed content.
var buildContent = source.BuildDashboardContent

// BuildView returns the full dashboard view result using registry-based dispatch.
// It resolves system state internally via buildSnapshot, normalizes the policy,
// dispatches to the active style, and injects Title and Hint chrome.
//
// now is the frame instant from the hosting region's clock, passed to styles
// through the StyleContext.
func BuildView(hints textlayout.TextHints, now time.Time) style.ViewData {
	// Registry-based dispatch: alias → fitness.
	res := style.ResolveStyle(dashboardRegistry, hints, "dashboard", "")
	ctx := res.Context(hints).WithFrameTime(now)

	// validate it's even possible to render anything on the attached surface region
	if ctx.Layout(0).AvailableContentWidth() == 0 || ctx.Layout(0).AvailableContentHeight() == 0 {
		return modekit.Message(ctx, "(too small)")
	}

	// Build the snapshot from OS queries; the policy resolves to its accent.
	v := source.View{DashboardContent: buildContent(), Accent: GetPolicy().ColorAccent.RGBA()}
	return res.Finish(res.Style.Build(v, ctx))
}
