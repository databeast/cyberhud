package styles

import (
	"github.com/databeast/cyberhud/display/modes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
)

// buildTimegraphStyle renders a time-series graph layout. It is functionally
// identical to the graph layout but produces non-static output suitable for
// fast-refresh panels with continuous sparkline animation.
func buildTimegraphStyle(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return guarded(ctx, v, buildGraph)
}
