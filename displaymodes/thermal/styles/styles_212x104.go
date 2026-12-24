package styles

import (
	"github.com/databeast/cyberhud/displaymodes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
)

// Thermal style declarations for 212x104 panels.

var GrayscaleSlow212x104OverviewStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 212, H: 104, Sub: "overview"},
	p:  Params{BuildFn: buildGrayscaleSlow212x104Overview},
}

// buildGrayscaleSlow212x104Overview builds the grayscale-slow-212x104-overview style with the overview layout.
func buildGrayscaleSlow212x104Overview(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(v, ctx, d)
}

var GrayscaleSlow212x104DetailStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 212, H: 104, Sub: "detail"},
	p:  Params{BuildFn: buildGrayscaleSlow212x104Detail},
}

// buildGrayscaleSlow212x104Detail builds the grayscale-slow-212x104-detail style with the detail layout.
func buildGrayscaleSlow212x104Detail(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(v, ctx, d)
}

var GrayscaleSlow212x104GraphStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 212, H: 104, Sub: "graph"},
	p:  Params{BuildFn: buildGrayscaleSlow212x104Graph},
}

// buildGrayscaleSlow212x104Graph builds the grayscale-slow-212x104-graph style with the graph layout.
func buildGrayscaleSlow212x104Graph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(v, ctx, d)
}

var GrayscaleSlow212x104MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 212, H: 104, Sub: "minimal"},
	p:  Params{BuildFn: buildGrayscaleSlow212x104Minimal},
}

// buildGrayscaleSlow212x104Minimal builds the grayscale-slow-212x104-minimal style with the minimal layout.
func buildGrayscaleSlow212x104Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var ColorSlow212x104OverviewStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 212, H: 104, Sub: "overview"},
	p:  Params{BuildFn: buildColorSlow212x104Overview},
}

// buildColorSlow212x104Overview builds the color-slow-212x104-overview style with the overview layout.
func buildColorSlow212x104Overview(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(v, ctx, d)
}

var ColorSlow212x104DetailStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 212, H: 104, Sub: "detail"},
	p:  Params{BuildFn: buildColorSlow212x104Detail},
}

// buildColorSlow212x104Detail builds the color-slow-212x104-detail style with the detail layout.
func buildColorSlow212x104Detail(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(v, ctx, d)
}

var ColorSlow212x104GraphStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 212, H: 104, Sub: "graph"},
	p:  Params{BuildFn: buildColorSlow212x104Graph},
}

// buildColorSlow212x104Graph builds the color-slow-212x104-graph style with the graph layout.
func buildColorSlow212x104Graph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(v, ctx, d)
}

var ColorSlow212x104MinimalStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 212, H: 104, Sub: "minimal"},
	p:  Params{BuildFn: buildColorSlow212x104Minimal},
}

// buildColorSlow212x104Minimal builds the color-slow-212x104-minimal style with the minimal layout.
func buildColorSlow212x104Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var GrayscaleSlow212x104CompactStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 212, H: 104, Sub: "compact"},
	p:  Params{BuildFn: buildGrayscaleSlow212x104Compact},
}

// buildGrayscaleSlow212x104Compact builds the grayscale-slow-212x104-compact style with the compact layout.
func buildGrayscaleSlow212x104Compact(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(v, ctx, d)
}

var ColorSlow212x104CompactStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 212, H: 104, Sub: "compact"},
	p:  Params{BuildFn: buildColorSlow212x104Compact},
}

// buildColorSlow212x104Compact builds the color-slow-212x104-compact style with the compact layout.
func buildColorSlow212x104Compact(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(v, ctx, d)
}

var GrayscaleSlow212x104FansStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 212, H: 104, Sub: "fans"},
	p:  Params{BuildFn: buildGrayscaleSlow212x104Fans},
}

// buildGrayscaleSlow212x104Fans builds the grayscale-slow-212x104-fans style with the fans layout.
func buildGrayscaleSlow212x104Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var ColorSlow212x104FansStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 212, H: 104, Sub: "fans"},
	p:  Params{BuildFn: buildColorSlow212x104Fans},
}

// buildColorSlow212x104Fans builds the color-slow-212x104-fans style with the fans layout.
func buildColorSlow212x104Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}
