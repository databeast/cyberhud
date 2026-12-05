package styles

import (
	"github.com/databeast/cyberhud/display/modes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
)

// buildTimegraphStyle renders a time-series graph layout. It is functionally
// identical to the graph layout but produces non-static output suitable for
// fast-refresh panels with continuous sparkline animation.
func buildTimegraphStyle(snapshot source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	if len(snapshot.Zones) == 0 {
		return style.ViewData{Items: []string{"no thermal data"}}
	}
	result := buildGraph(snapshot, pol, ctx)
	if len(result.Items) == 0 || allEmptyItems(result.Items) {
		result.Items = []string{"thermal"}
	}
	return result
}
