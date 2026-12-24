package styles

import (
	"github.com/databeast/cyberhud/displaymodes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
)

// Thermal style declarations for 400x300 panels.

var GrayscaleSlow400x300OverviewStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 400, H: 300, Sub: "overview"},
	p:  Params{BuildFn: buildGrayscaleSlow400x300Overview},
}

// buildGrayscaleSlow400x300Overview builds the grayscale-slow-400x300-overview style with the overview layout.
func buildGrayscaleSlow400x300Overview(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(v, ctx, d)
}

var GrayscaleSlow400x300DetailStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 400, H: 300, Sub: "detail"},
	p:  Params{BuildFn: buildGrayscaleSlow400x300Detail},
}

// buildGrayscaleSlow400x300Detail builds the grayscale-slow-400x300-detail style with the detail layout.
func buildGrayscaleSlow400x300Detail(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(v, ctx, d)
}

var GrayscaleSlow400x300GraphStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 400, H: 300, Sub: "graph"},
	p:  Params{BuildFn: buildGrayscaleSlow400x300Graph},
}

// buildGrayscaleSlow400x300Graph builds the grayscale-slow-400x300-graph style with the graph layout.
func buildGrayscaleSlow400x300Graph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(v, ctx, d)
}

var GrayscaleSlow400x300MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 400, H: 300, Sub: "minimal"},
	p:  Params{BuildFn: buildGrayscaleSlow400x300Minimal},
}

// buildGrayscaleSlow400x300Minimal builds the grayscale-slow-400x300-minimal style with the minimal layout.
func buildGrayscaleSlow400x300Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var GrayscaleFast400x300OverviewStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 400, H: 300, Sub: "overview"},
	p:  Params{BuildFn: buildGrayscaleFast400x300Overview},
}

// buildGrayscaleFast400x300Overview builds the grayscale-fast-400x300-overview style with the overview layout.
func buildGrayscaleFast400x300Overview(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(v, ctx, d)
}

var GrayscaleFast400x300TimegraphStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 400, H: 300, Sub: "timegraph"},
	p:  Params{BuildFn: buildGrayscaleFast400x300Timegraph},
}

// buildGrayscaleFast400x300Timegraph builds the grayscale-fast-400x300-timegraph style with the timegraph layout.
func buildGrayscaleFast400x300Timegraph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildTimegraphStyle(v, ctx, d)
}

var GrayscaleFast400x300DetailStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 400, H: 300, Sub: "detail"},
	p:  Params{BuildFn: buildGrayscaleFast400x300Detail},
}

// buildGrayscaleFast400x300Detail builds the grayscale-fast-400x300-detail style with the detail layout.
func buildGrayscaleFast400x300Detail(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(v, ctx, d)
}

var GrayscaleFast400x300GraphStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 400, H: 300, Sub: "graph"},
	p:  Params{BuildFn: buildGrayscaleFast400x300Graph},
}

// buildGrayscaleFast400x300Graph builds the grayscale-fast-400x300-graph style with the graph layout.
func buildGrayscaleFast400x300Graph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(v, ctx, d)
}

var GrayscaleFast400x300MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 400, H: 300, Sub: "minimal"},
	p:  Params{BuildFn: buildGrayscaleFast400x300Minimal},
}

// buildGrayscaleFast400x300Minimal builds the grayscale-fast-400x300-minimal style with the minimal layout.
func buildGrayscaleFast400x300Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var ColorSlow400x300OverviewStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 400, H: 300, Sub: "overview"},
	p:  Params{BuildFn: buildColorSlow400x300Overview},
}

// buildColorSlow400x300Overview builds the color-slow-400x300-overview style with the overview layout.
func buildColorSlow400x300Overview(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(v, ctx, d)
}

var ColorSlow400x300DetailStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 400, H: 300, Sub: "detail"},
	p:  Params{BuildFn: buildColorSlow400x300Detail},
}

// buildColorSlow400x300Detail builds the color-slow-400x300-detail style with the detail layout.
func buildColorSlow400x300Detail(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(v, ctx, d)
}

var ColorSlow400x300GraphStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 400, H: 300, Sub: "graph"},
	p:  Params{BuildFn: buildColorSlow400x300Graph},
}

// buildColorSlow400x300Graph builds the color-slow-400x300-graph style with the graph layout.
func buildColorSlow400x300Graph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(v, ctx, d)
}

var ColorSlow400x300MinimalStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 400, H: 300, Sub: "minimal"},
	p:  Params{BuildFn: buildColorSlow400x300Minimal},
}

// buildColorSlow400x300Minimal builds the color-slow-400x300-minimal style with the minimal layout.
func buildColorSlow400x300Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var GrayscaleSlow400x300FansStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 400, H: 300, Sub: "fans"},
	p:  Params{BuildFn: buildGrayscaleSlow400x300Fans},
}

// buildGrayscaleSlow400x300Fans builds the grayscale-slow-400x300-fans style with the fans layout.
func buildGrayscaleSlow400x300Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var GrayscaleFast400x300FansStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 400, H: 300, Sub: "fans"},
	p:  Params{BuildFn: buildGrayscaleFast400x300Fans},
}

// buildGrayscaleFast400x300Fans builds the grayscale-fast-400x300-fans style with the fans layout.
func buildGrayscaleFast400x300Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var ColorSlow400x300FansStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 400, H: 300, Sub: "fans"},
	p:  Params{BuildFn: buildColorSlow400x300Fans},
}

// buildColorSlow400x300Fans builds the color-slow-400x300-fans style with the fans layout.
func buildColorSlow400x300Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}
