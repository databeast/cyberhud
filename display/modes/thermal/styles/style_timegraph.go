package styles

import (
	"github.com/databeast/cyberhud/display/modes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
)

// buildTimegraphStyle renders a time-series graph layout. It builds the same
// view as the graph layout; it is registered as its own style for fast-refresh
// panels.
func buildTimegraphStyle(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return guarded(ctx, v, buildGraph)
}
