package styles

import (
	"github.com/databeast/cyberhud/displaymodes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
)

// Thermal style declarations for 480x320 panels.

var MonoSlow480x320OverviewStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 480, H: 320, Sub: "overview"},
	p:  Params{BuildFn: buildMonoSlow480x320Overview},
}

// buildMonoSlow480x320Overview builds the mono-slow-480x320-overview style with the overview layout.
func buildMonoSlow480x320Overview(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(v, ctx, d)
}

var MonoSlow480x320DetailStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 480, H: 320, Sub: "detail"},
	p:  Params{BuildFn: buildMonoSlow480x320Detail},
}

// buildMonoSlow480x320Detail builds the mono-slow-480x320-detail style with the detail layout.
func buildMonoSlow480x320Detail(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(v, ctx, d)
}

var MonoSlow480x320GraphStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 480, H: 320, Sub: "graph"},
	p:  Params{BuildFn: buildMonoSlow480x320Graph},
}

// buildMonoSlow480x320Graph builds the mono-slow-480x320-graph style with the graph layout.
func buildMonoSlow480x320Graph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(v, ctx, d)
}

var MonoSlow480x320MinimalStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 480, H: 320, Sub: "minimal"},
	p:  Params{BuildFn: buildMonoSlow480x320Minimal},
}

// buildMonoSlow480x320Minimal builds the mono-slow-480x320-minimal style with the minimal layout.
func buildMonoSlow480x320Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var GrayscaleSlow480x320OverviewStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 480, H: 320, Sub: "overview"},
	p:  Params{BuildFn: buildGrayscaleSlow480x320Overview},
}

// buildGrayscaleSlow480x320Overview builds the grayscale-slow-480x320-overview style with the overview layout.
func buildGrayscaleSlow480x320Overview(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(v, ctx, d)
}

var GrayscaleSlow480x320DetailStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 480, H: 320, Sub: "detail"},
	p:  Params{BuildFn: buildGrayscaleSlow480x320Detail},
}

// buildGrayscaleSlow480x320Detail builds the grayscale-slow-480x320-detail style with the detail layout.
func buildGrayscaleSlow480x320Detail(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(v, ctx, d)
}

var GrayscaleSlow480x320GraphStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 480, H: 320, Sub: "graph"},
	p:  Params{BuildFn: buildGrayscaleSlow480x320Graph},
}

// buildGrayscaleSlow480x320Graph builds the grayscale-slow-480x320-graph style with the graph layout.
func buildGrayscaleSlow480x320Graph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(v, ctx, d)
}

var GrayscaleSlow480x320MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 480, H: 320, Sub: "minimal"},
	p:  Params{BuildFn: buildGrayscaleSlow480x320Minimal},
}

// buildGrayscaleSlow480x320Minimal builds the grayscale-slow-480x320-minimal style with the minimal layout.
func buildGrayscaleSlow480x320Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var GrayscaleFast480x320OverviewStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 320, Sub: "overview"},
	p:  Params{BuildFn: buildGrayscaleFast480x320Overview},
}

// buildGrayscaleFast480x320Overview builds the grayscale-fast-480x320-overview style with the overview layout.
func buildGrayscaleFast480x320Overview(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(v, ctx, d)
}

var GrayscaleFast480x320TimegraphStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 320, Sub: "timegraph"},
	p:  Params{BuildFn: buildGrayscaleFast480x320Timegraph},
}

// buildGrayscaleFast480x320Timegraph builds the grayscale-fast-480x320-timegraph style with the timegraph layout.
func buildGrayscaleFast480x320Timegraph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildTimegraphStyle(v, ctx, d)
}

var GrayscaleFast480x320DetailStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 320, Sub: "detail"},
	p:  Params{BuildFn: buildGrayscaleFast480x320Detail},
}

// buildGrayscaleFast480x320Detail builds the grayscale-fast-480x320-detail style with the detail layout.
func buildGrayscaleFast480x320Detail(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(v, ctx, d)
}

var GrayscaleFast480x320GraphStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 320, Sub: "graph"},
	p:  Params{BuildFn: buildGrayscaleFast480x320Graph},
}

// buildGrayscaleFast480x320Graph builds the grayscale-fast-480x320-graph style with the graph layout.
func buildGrayscaleFast480x320Graph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(v, ctx, d)
}

var GrayscaleFast480x320MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 320, Sub: "minimal"},
	p:  Params{BuildFn: buildGrayscaleFast480x320Minimal},
}

// buildGrayscaleFast480x320Minimal builds the grayscale-fast-480x320-minimal style with the minimal layout.
func buildGrayscaleFast480x320Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var ColorSlow480x320OverviewStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 480, H: 320, Sub: "overview"},
	p:  Params{BuildFn: buildColorSlow480x320Overview},
}

// buildColorSlow480x320Overview builds the color-slow-480x320-overview style with the overview layout.
func buildColorSlow480x320Overview(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(v, ctx, d)
}

var ColorSlow480x320DetailStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 480, H: 320, Sub: "detail"},
	p:  Params{BuildFn: buildColorSlow480x320Detail},
}

// buildColorSlow480x320Detail builds the color-slow-480x320-detail style with the detail layout.
func buildColorSlow480x320Detail(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(v, ctx, d)
}

var ColorSlow480x320GraphStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 480, H: 320, Sub: "graph"},
	p:  Params{BuildFn: buildColorSlow480x320Graph},
}

// buildColorSlow480x320Graph builds the color-slow-480x320-graph style with the graph layout.
func buildColorSlow480x320Graph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(v, ctx, d)
}

var ColorSlow480x320MinimalStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 480, H: 320, Sub: "minimal"},
	p:  Params{BuildFn: buildColorSlow480x320Minimal},
}

// buildColorSlow480x320Minimal builds the color-slow-480x320-minimal style with the minimal layout.
func buildColorSlow480x320Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var ColorFast480x320OverviewStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 480, H: 320, Sub: "overview"},
	p:  Params{BuildFn: buildColorFast480x320Overview},
}

// buildColorFast480x320Overview builds the color-fast-480x320-overview style with the overview layout.
func buildColorFast480x320Overview(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(v, ctx, d)
}

var ColorFast480x320TimegraphStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 480, H: 320, Sub: "timegraph"},
	p:  Params{BuildFn: buildColorFast480x320Timegraph},
}

// buildColorFast480x320Timegraph builds the color-fast-480x320-timegraph style with the timegraph layout.
func buildColorFast480x320Timegraph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildTimegraphStyle(v, ctx, d)
}

var ColorFast480x320DetailStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 480, H: 320, Sub: "detail"},
	p:  Params{BuildFn: buildColorFast480x320Detail},
}

// buildColorFast480x320Detail builds the color-fast-480x320-detail style with the detail layout.
func buildColorFast480x320Detail(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(v, ctx, d)
}

var ColorFast480x320GraphStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 480, H: 320, Sub: "graph"},
	p:  Params{BuildFn: buildColorFast480x320Graph},
}

// buildColorFast480x320Graph builds the color-fast-480x320-graph style with the graph layout.
func buildColorFast480x320Graph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(v, ctx, d)
}

var ColorFast480x320MinimalStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 480, H: 320, Sub: "minimal"},
	p:  Params{BuildFn: buildColorFast480x320Minimal},
}

// buildColorFast480x320Minimal builds the color-fast-480x320-minimal style with the minimal layout.
func buildColorFast480x320Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var MonoSlow480x320FansStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 480, H: 320, Sub: "fans"},
	p:  Params{BuildFn: buildMonoSlow480x320Fans},
}

// buildMonoSlow480x320Fans builds the mono-slow-480x320-fans style with the fans layout.
func buildMonoSlow480x320Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var GrayscaleSlow480x320FansStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 480, H: 320, Sub: "fans"},
	p:  Params{BuildFn: buildGrayscaleSlow480x320Fans},
}

// buildGrayscaleSlow480x320Fans builds the grayscale-slow-480x320-fans style with the fans layout.
func buildGrayscaleSlow480x320Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var GrayscaleFast480x320FansStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 320, Sub: "fans"},
	p:  Params{BuildFn: buildGrayscaleFast480x320Fans},
}

// buildGrayscaleFast480x320Fans builds the grayscale-fast-480x320-fans style with the fans layout.
func buildGrayscaleFast480x320Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var ColorSlow480x320FansStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 480, H: 320, Sub: "fans"},
	p:  Params{BuildFn: buildColorSlow480x320Fans},
}

// buildColorSlow480x320Fans builds the color-slow-480x320-fans style with the fans layout.
func buildColorSlow480x320Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var ColorFast480x320FansStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 480, H: 320, Sub: "fans"},
	p:  Params{BuildFn: buildColorFast480x320Fans},
}

// buildColorFast480x320Fans builds the color-fast-480x320-fans style with the fans layout.
func buildColorFast480x320Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}
