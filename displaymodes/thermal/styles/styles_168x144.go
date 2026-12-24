package styles

import (
	"github.com/databeast/cyberhud/displaymodes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
)

// Thermal style declarations for 168x144 panels.

var MonoFast168x144OverviewStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 168, H: 144, Sub: "overview"},
	p:  Params{BuildFn: buildMonoFast168x144Overview},
}

// buildMonoFast168x144Overview builds the mono-fast-168x144-overview style with the overview layout.
func buildMonoFast168x144Overview(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(v, ctx, d)
}

var MonoFast168x144CompactStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 168, H: 144, Sub: "compact"},
	p:  Params{BuildFn: buildMonoFast168x144Compact},
}

// buildMonoFast168x144Compact builds the mono-fast-168x144-compact style with the compact layout.
func buildMonoFast168x144Compact(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(v, ctx, d)
}

var MonoFast168x144FansStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 168, H: 144, Sub: "fans"},
	p:  Params{BuildFn: buildMonoFast168x144Fans},
}

// buildMonoFast168x144Fans builds the mono-fast-168x144-fans style with the fans layout.
func buildMonoFast168x144Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}
