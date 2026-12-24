package styles

import (
	"github.com/databeast/cyberhud/displaymodes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
)

// Thermal style declarations for 264x176 panels.

var GrayscaleSlow264x176OverviewStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 264, H: 176, Sub: "overview"},
	p:  Params{BuildFn: buildGrayscaleSlow264x176Overview},
}

// buildGrayscaleSlow264x176Overview builds the grayscale-slow-264x176-overview style with the overview layout.
func buildGrayscaleSlow264x176Overview(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(v, ctx, d)
}

var GrayscaleSlow264x176DetailStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 264, H: 176, Sub: "detail"},
	p:  Params{BuildFn: buildGrayscaleSlow264x176Detail},
}

// buildGrayscaleSlow264x176Detail builds the grayscale-slow-264x176-detail style with the detail layout.
func buildGrayscaleSlow264x176Detail(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(v, ctx, d)
}

var GrayscaleSlow264x176GraphStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 264, H: 176, Sub: "graph"},
	p:  Params{BuildFn: buildGrayscaleSlow264x176Graph},
}

// buildGrayscaleSlow264x176Graph builds the grayscale-slow-264x176-graph style with the graph layout.
func buildGrayscaleSlow264x176Graph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(v, ctx, d)
}

var GrayscaleSlow264x176MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 264, H: 176, Sub: "minimal"},
	p:  Params{BuildFn: buildGrayscaleSlow264x176Minimal},
}

// buildGrayscaleSlow264x176Minimal builds the grayscale-slow-264x176-minimal style with the minimal layout.
func buildGrayscaleSlow264x176Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var ColorSlow264x176OverviewStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 264, H: 176, Sub: "overview"},
	p:  Params{BuildFn: buildColorSlow264x176Overview},
}

// buildColorSlow264x176Overview builds the color-slow-264x176-overview style with the overview layout.
func buildColorSlow264x176Overview(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(v, ctx, d)
}

var ColorSlow264x176DetailStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 264, H: 176, Sub: "detail"},
	p:  Params{BuildFn: buildColorSlow264x176Detail},
}

// buildColorSlow264x176Detail builds the color-slow-264x176-detail style with the detail layout.
func buildColorSlow264x176Detail(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(v, ctx, d)
}

var ColorSlow264x176GraphStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 264, H: 176, Sub: "graph"},
	p:  Params{BuildFn: buildColorSlow264x176Graph},
}

// buildColorSlow264x176Graph builds the color-slow-264x176-graph style with the graph layout.
func buildColorSlow264x176Graph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(v, ctx, d)
}

var ColorSlow264x176MinimalStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 264, H: 176, Sub: "minimal"},
	p:  Params{BuildFn: buildColorSlow264x176Minimal},
}

// buildColorSlow264x176Minimal builds the color-slow-264x176-minimal style with the minimal layout.
func buildColorSlow264x176Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var GrayscaleSlow264x176CompactStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 264, H: 176, Sub: "compact"},
	p:  Params{BuildFn: buildGrayscaleSlow264x176Compact},
}

// buildGrayscaleSlow264x176Compact builds the grayscale-slow-264x176-compact style with the compact layout.
func buildGrayscaleSlow264x176Compact(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(v, ctx, d)
}

var ColorSlow264x176CompactStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 264, H: 176, Sub: "compact"},
	p:  Params{BuildFn: buildColorSlow264x176Compact},
}

// buildColorSlow264x176Compact builds the color-slow-264x176-compact style with the compact layout.
func buildColorSlow264x176Compact(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(v, ctx, d)
}

var GrayscaleSlow264x176FansStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 264, H: 176, Sub: "fans"},
	p:  Params{BuildFn: buildGrayscaleSlow264x176Fans},
}

// buildGrayscaleSlow264x176Fans builds the grayscale-slow-264x176-fans style with the fans layout.
func buildGrayscaleSlow264x176Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var ColorSlow264x176FansStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 264, H: 176, Sub: "fans"},
	p:  Params{BuildFn: buildColorSlow264x176Fans},
}

// buildColorSlow264x176Fans builds the color-slow-264x176-fans style with the fans layout.
func buildColorSlow264x176Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}
