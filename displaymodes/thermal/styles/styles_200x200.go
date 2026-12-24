package styles

import (
	"github.com/databeast/cyberhud/displaymodes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
)

// Thermal style declarations for 200x200 panels.

var MonoSlow200x200OverviewStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 200, H: 200, Sub: "overview"},
	p:  Params{BuildFn: buildMonoSlow200x200Overview},
}

// buildMonoSlow200x200Overview builds the mono-slow-200x200-overview style with the overview layout.
func buildMonoSlow200x200Overview(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(v, ctx, d)
}

var GrayscaleSlow200x200OverviewStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 200, H: 200, Sub: "overview"},
	p:  Params{BuildFn: buildGrayscaleSlow200x200Overview},
}

// buildGrayscaleSlow200x200Overview builds the grayscale-slow-200x200-overview style with the overview layout.
func buildGrayscaleSlow200x200Overview(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(v, ctx, d)
}

var GrayscaleSlow200x200DetailStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 200, H: 200, Sub: "detail"},
	p:  Params{BuildFn: buildGrayscaleSlow200x200Detail},
}

// buildGrayscaleSlow200x200Detail builds the grayscale-slow-200x200-detail style with the detail layout.
func buildGrayscaleSlow200x200Detail(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(v, ctx, d)
}

var GrayscaleSlow200x200GraphStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 200, H: 200, Sub: "graph"},
	p:  Params{BuildFn: buildGrayscaleSlow200x200Graph},
}

// buildGrayscaleSlow200x200Graph builds the grayscale-slow-200x200-graph style with the graph layout.
func buildGrayscaleSlow200x200Graph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(v, ctx, d)
}

var GrayscaleSlow200x200MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 200, H: 200, Sub: "minimal"},
	p:  Params{BuildFn: buildGrayscaleSlow200x200Minimal},
}

// buildGrayscaleSlow200x200Minimal builds the grayscale-slow-200x200-minimal style with the minimal layout.
func buildGrayscaleSlow200x200Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var ColorSlow200x200OverviewStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 200, H: 200, Sub: "overview"},
	p:  Params{BuildFn: buildColorSlow200x200Overview},
}

// buildColorSlow200x200Overview builds the color-slow-200x200-overview style with the overview layout.
func buildColorSlow200x200Overview(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(v, ctx, d)
}

var ColorSlow200x200DetailStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 200, H: 200, Sub: "detail"},
	p:  Params{BuildFn: buildColorSlow200x200Detail},
}

// buildColorSlow200x200Detail builds the color-slow-200x200-detail style with the detail layout.
func buildColorSlow200x200Detail(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(v, ctx, d)
}

var ColorSlow200x200GraphStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 200, H: 200, Sub: "graph"},
	p:  Params{BuildFn: buildColorSlow200x200Graph},
}

// buildColorSlow200x200Graph builds the color-slow-200x200-graph style with the graph layout.
func buildColorSlow200x200Graph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(v, ctx, d)
}

var ColorSlow200x200MinimalStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 200, H: 200, Sub: "minimal"},
	p:  Params{BuildFn: buildColorSlow200x200Minimal},
}

// buildColorSlow200x200Minimal builds the color-slow-200x200-minimal style with the minimal layout.
func buildColorSlow200x200Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var MonoSlow200x200CompactStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 200, H: 200, Sub: "compact"},
	p:  Params{BuildFn: buildMonoSlow200x200Compact},
}

// buildMonoSlow200x200Compact builds the mono-slow-200x200-compact style with the compact layout.
func buildMonoSlow200x200Compact(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(v, ctx, d)
}

var GrayscaleSlow200x200CompactStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 200, H: 200, Sub: "compact"},
	p:  Params{BuildFn: buildGrayscaleSlow200x200Compact},
}

// buildGrayscaleSlow200x200Compact builds the grayscale-slow-200x200-compact style with the compact layout.
func buildGrayscaleSlow200x200Compact(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(v, ctx, d)
}

var ColorSlow200x200CompactStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 200, H: 200, Sub: "compact"},
	p:  Params{BuildFn: buildColorSlow200x200Compact},
}

// buildColorSlow200x200Compact builds the color-slow-200x200-compact style with the compact layout.
func buildColorSlow200x200Compact(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(v, ctx, d)
}

var MonoSlow200x200FansStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 200, H: 200, Sub: "fans"},
	p:  Params{BuildFn: buildMonoSlow200x200Fans},
}

// buildMonoSlow200x200Fans builds the mono-slow-200x200-fans style with the fans layout.
func buildMonoSlow200x200Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var GrayscaleSlow200x200FansStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 200, H: 200, Sub: "fans"},
	p:  Params{BuildFn: buildGrayscaleSlow200x200Fans},
}

// buildGrayscaleSlow200x200Fans builds the grayscale-slow-200x200-fans style with the fans layout.
func buildGrayscaleSlow200x200Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var ColorSlow200x200FansStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 200, H: 200, Sub: "fans"},
	p:  Params{BuildFn: buildColorSlow200x200Fans},
}

// buildColorSlow200x200Fans builds the color-slow-200x200-fans style with the fans layout.
func buildColorSlow200x200Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}
