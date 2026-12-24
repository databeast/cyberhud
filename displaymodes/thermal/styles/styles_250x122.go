package styles

import (
	"github.com/databeast/cyberhud/displaymodes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
)

// Thermal style declarations for 250x122 panels.

var MonoSlow250x122OverviewStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 250, H: 122, Sub: "overview"},
	p:  Params{BuildFn: buildMonoSlow250x122Overview},
}

// buildMonoSlow250x122Overview builds the mono-slow-250x122-overview style with the overview layout.
func buildMonoSlow250x122Overview(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(v, ctx, d)
}

var GrayscaleSlow250x122OverviewStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 250, H: 122, Sub: "overview"},
	p:  Params{BuildFn: buildGrayscaleSlow250x122Overview},
}

// buildGrayscaleSlow250x122Overview builds the grayscale-slow-250x122-overview style with the overview layout.
func buildGrayscaleSlow250x122Overview(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(v, ctx, d)
}

var GrayscaleSlow250x122DetailStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 250, H: 122, Sub: "detail"},
	p:  Params{BuildFn: buildGrayscaleSlow250x122Detail},
}

// buildGrayscaleSlow250x122Detail builds the grayscale-slow-250x122-detail style with the detail layout.
func buildGrayscaleSlow250x122Detail(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(v, ctx, d)
}

var GrayscaleSlow250x122GraphStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 250, H: 122, Sub: "graph"},
	p:  Params{BuildFn: buildGrayscaleSlow250x122Graph},
}

// buildGrayscaleSlow250x122Graph builds the grayscale-slow-250x122-graph style with the graph layout.
func buildGrayscaleSlow250x122Graph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(v, ctx, d)
}

var GrayscaleSlow250x122MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 250, H: 122, Sub: "minimal"},
	p:  Params{BuildFn: buildGrayscaleSlow250x122Minimal},
}

// buildGrayscaleSlow250x122Minimal builds the grayscale-slow-250x122-minimal style with the minimal layout.
func buildGrayscaleSlow250x122Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var ColorSlow250x122OverviewStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 250, H: 122, Sub: "overview"},
	p:  Params{BuildFn: buildColorSlow250x122Overview},
}

// buildColorSlow250x122Overview builds the color-slow-250x122-overview style with the overview layout.
func buildColorSlow250x122Overview(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(v, ctx, d)
}

var ColorSlow250x122DetailStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 250, H: 122, Sub: "detail"},
	p:  Params{BuildFn: buildColorSlow250x122Detail},
}

// buildColorSlow250x122Detail builds the color-slow-250x122-detail style with the detail layout.
func buildColorSlow250x122Detail(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(v, ctx, d)
}

var ColorSlow250x122GraphStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 250, H: 122, Sub: "graph"},
	p:  Params{BuildFn: buildColorSlow250x122Graph},
}

// buildColorSlow250x122Graph builds the color-slow-250x122-graph style with the graph layout.
func buildColorSlow250x122Graph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(v, ctx, d)
}

var ColorSlow250x122MinimalStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 250, H: 122, Sub: "minimal"},
	p:  Params{BuildFn: buildColorSlow250x122Minimal},
}

// buildColorSlow250x122Minimal builds the color-slow-250x122-minimal style with the minimal layout.
func buildColorSlow250x122Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var MonoSlow250x122CompactStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 250, H: 122, Sub: "compact"},
	p:  Params{BuildFn: buildMonoSlow250x122Compact},
}

// buildMonoSlow250x122Compact builds the mono-slow-250x122-compact style with the compact layout.
func buildMonoSlow250x122Compact(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(v, ctx, d)
}

var GrayscaleSlow250x122CompactStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 250, H: 122, Sub: "compact"},
	p:  Params{BuildFn: buildGrayscaleSlow250x122Compact},
}

// buildGrayscaleSlow250x122Compact builds the grayscale-slow-250x122-compact style with the compact layout.
func buildGrayscaleSlow250x122Compact(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(v, ctx, d)
}

var ColorSlow250x122CompactStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 250, H: 122, Sub: "compact"},
	p:  Params{BuildFn: buildColorSlow250x122Compact},
}

// buildColorSlow250x122Compact builds the color-slow-250x122-compact style with the compact layout.
func buildColorSlow250x122Compact(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(v, ctx, d)
}

var MonoSlow250x122FansStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 250, H: 122, Sub: "fans"},
	p:  Params{BuildFn: buildMonoSlow250x122Fans},
}

// buildMonoSlow250x122Fans builds the mono-slow-250x122-fans style with the fans layout.
func buildMonoSlow250x122Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var GrayscaleSlow250x122FansStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 250, H: 122, Sub: "fans"},
	p:  Params{BuildFn: buildGrayscaleSlow250x122Fans},
}

// buildGrayscaleSlow250x122Fans builds the grayscale-slow-250x122-fans style with the fans layout.
func buildGrayscaleSlow250x122Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var ColorSlow250x122FansStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 250, H: 122, Sub: "fans"},
	p:  Params{BuildFn: buildColorSlow250x122Fans},
}

// buildColorSlow250x122Fans builds the color-slow-250x122-fans style with the fans layout.
func buildColorSlow250x122Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}
