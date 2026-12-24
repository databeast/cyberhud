package styles

import (
	"github.com/databeast/cyberhud/displaymodes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
)

// Thermal style declarations for 296x128 panels.

var GrayscaleSlow296x128OverviewStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 296, H: 128, Sub: "overview"},
	p:  Params{BuildFn: buildGrayscaleSlow296x128Overview},
}

// buildGrayscaleSlow296x128Overview builds the grayscale-slow-296x128-overview style with the overview layout.
func buildGrayscaleSlow296x128Overview(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(v, ctx, d)
}

var GrayscaleSlow296x128DetailStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 296, H: 128, Sub: "detail"},
	p:  Params{BuildFn: buildGrayscaleSlow296x128Detail},
}

// buildGrayscaleSlow296x128Detail builds the grayscale-slow-296x128-detail style with the detail layout.
func buildGrayscaleSlow296x128Detail(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(v, ctx, d)
}

var GrayscaleSlow296x128GraphStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 296, H: 128, Sub: "graph"},
	p:  Params{BuildFn: buildGrayscaleSlow296x128Graph},
}

// buildGrayscaleSlow296x128Graph builds the grayscale-slow-296x128-graph style with the graph layout.
func buildGrayscaleSlow296x128Graph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(v, ctx, d)
}

var GrayscaleSlow296x128MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 296, H: 128, Sub: "minimal"},
	p:  Params{BuildFn: buildGrayscaleSlow296x128Minimal},
}

// buildGrayscaleSlow296x128Minimal builds the grayscale-slow-296x128-minimal style with the minimal layout.
func buildGrayscaleSlow296x128Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var ColorSlow296x128OverviewStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 296, H: 128, Sub: "overview"},
	p:  Params{BuildFn: buildColorSlow296x128Overview},
}

// buildColorSlow296x128Overview builds the color-slow-296x128-overview style with the overview layout.
func buildColorSlow296x128Overview(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(v, ctx, d)
}

var ColorSlow296x128DetailStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 296, H: 128, Sub: "detail"},
	p:  Params{BuildFn: buildColorSlow296x128Detail},
}

// buildColorSlow296x128Detail builds the color-slow-296x128-detail style with the detail layout.
func buildColorSlow296x128Detail(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(v, ctx, d)
}

var ColorSlow296x128GraphStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 296, H: 128, Sub: "graph"},
	p:  Params{BuildFn: buildColorSlow296x128Graph},
}

// buildColorSlow296x128Graph builds the color-slow-296x128-graph style with the graph layout.
func buildColorSlow296x128Graph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(v, ctx, d)
}

var ColorSlow296x128MinimalStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 296, H: 128, Sub: "minimal"},
	p:  Params{BuildFn: buildColorSlow296x128Minimal},
}

// buildColorSlow296x128Minimal builds the color-slow-296x128-minimal style with the minimal layout.
func buildColorSlow296x128Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var GrayscaleSlow296x128CompactStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 296, H: 128, Sub: "compact"},
	p:  Params{BuildFn: buildGrayscaleSlow296x128Compact},
}

// buildGrayscaleSlow296x128Compact builds the grayscale-slow-296x128-compact style with the compact layout.
func buildGrayscaleSlow296x128Compact(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(v, ctx, d)
}

var ColorSlow296x128CompactStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 296, H: 128, Sub: "compact"},
	p:  Params{BuildFn: buildColorSlow296x128Compact},
}

// buildColorSlow296x128Compact builds the color-slow-296x128-compact style with the compact layout.
func buildColorSlow296x128Compact(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(v, ctx, d)
}

var GrayscaleSlow296x128FansStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 296, H: 128, Sub: "fans"},
	p:  Params{BuildFn: buildGrayscaleSlow296x128Fans},
}

// buildGrayscaleSlow296x128Fans builds the grayscale-slow-296x128-fans style with the fans layout.
func buildGrayscaleSlow296x128Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var ColorSlow296x128FansStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 296, H: 128, Sub: "fans"},
	p:  Params{BuildFn: buildColorSlow296x128Fans},
}

// buildColorSlow296x128Fans builds the color-slow-296x128-fans style with the fans layout.
func buildColorSlow296x128Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}
