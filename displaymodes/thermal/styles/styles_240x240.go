package styles

import (
	"github.com/databeast/cyberhud/displaymodes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
)

// Thermal style declarations for 240x240 panels.

var MonoSlow240x240OverviewStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 240, Sub: "overview"},
	p:  Params{BuildFn: buildMonoSlow240x240Overview},
}

// buildMonoSlow240x240Overview builds the mono-slow-240x240-overview style with the overview layout.
func buildMonoSlow240x240Overview(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(v, ctx, d)
}

var MonoSlow240x240DetailStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 240, Sub: "detail"},
	p:  Params{BuildFn: buildMonoSlow240x240Detail},
}

// buildMonoSlow240x240Detail builds the mono-slow-240x240-detail style with the detail layout.
func buildMonoSlow240x240Detail(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(v, ctx, d)
}

var MonoSlow240x240GraphStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 240, Sub: "graph"},
	p:  Params{BuildFn: buildMonoSlow240x240Graph},
}

// buildMonoSlow240x240Graph builds the mono-slow-240x240-graph style with the graph layout.
func buildMonoSlow240x240Graph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(v, ctx, d)
}

var MonoSlow240x240MinimalStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 240, Sub: "minimal"},
	p:  Params{BuildFn: buildMonoSlow240x240Minimal},
}

// buildMonoSlow240x240Minimal builds the mono-slow-240x240-minimal style with the minimal layout.
func buildMonoSlow240x240Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var GrayscaleSlow240x240OverviewStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 240, Sub: "overview"},
	p:  Params{BuildFn: buildGrayscaleSlow240x240Overview},
}

// buildGrayscaleSlow240x240Overview builds the grayscale-slow-240x240-overview style with the overview layout.
func buildGrayscaleSlow240x240Overview(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(v, ctx, d)
}

var GrayscaleSlow240x240DetailStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 240, Sub: "detail"},
	p:  Params{BuildFn: buildGrayscaleSlow240x240Detail},
}

// buildGrayscaleSlow240x240Detail builds the grayscale-slow-240x240-detail style with the detail layout.
func buildGrayscaleSlow240x240Detail(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(v, ctx, d)
}

var GrayscaleSlow240x240GraphStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 240, Sub: "graph"},
	p:  Params{BuildFn: buildGrayscaleSlow240x240Graph},
}

// buildGrayscaleSlow240x240Graph builds the grayscale-slow-240x240-graph style with the graph layout.
func buildGrayscaleSlow240x240Graph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(v, ctx, d)
}

var GrayscaleSlow240x240MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 240, Sub: "minimal"},
	p:  Params{BuildFn: buildGrayscaleSlow240x240Minimal},
}

// buildGrayscaleSlow240x240Minimal builds the grayscale-slow-240x240-minimal style with the minimal layout.
func buildGrayscaleSlow240x240Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var GrayscaleFast240x240OverviewStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 240, Sub: "overview"},
	p:  Params{BuildFn: buildGrayscaleFast240x240Overview},
}

// buildGrayscaleFast240x240Overview builds the grayscale-fast-240x240-overview style with the overview layout.
func buildGrayscaleFast240x240Overview(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(v, ctx, d)
}

var GrayscaleFast240x240TimegraphStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 240, Sub: "timegraph"},
	p:  Params{BuildFn: buildGrayscaleFast240x240Timegraph},
}

// buildGrayscaleFast240x240Timegraph builds the grayscale-fast-240x240-timegraph style with the timegraph layout.
func buildGrayscaleFast240x240Timegraph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildTimegraphStyle(v, ctx, d)
}

var GrayscaleFast240x240DetailStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 240, Sub: "detail"},
	p:  Params{BuildFn: buildGrayscaleFast240x240Detail},
}

// buildGrayscaleFast240x240Detail builds the grayscale-fast-240x240-detail style with the detail layout.
func buildGrayscaleFast240x240Detail(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(v, ctx, d)
}

var GrayscaleFast240x240GraphStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 240, Sub: "graph"},
	p:  Params{BuildFn: buildGrayscaleFast240x240Graph},
}

// buildGrayscaleFast240x240Graph builds the grayscale-fast-240x240-graph style with the graph layout.
func buildGrayscaleFast240x240Graph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(v, ctx, d)
}

var GrayscaleFast240x240MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 240, Sub: "minimal"},
	p:  Params{BuildFn: buildGrayscaleFast240x240Minimal},
}

// buildGrayscaleFast240x240Minimal builds the grayscale-fast-240x240-minimal style with the minimal layout.
func buildGrayscaleFast240x240Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var ColorSlow240x240OverviewStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 240, Sub: "overview"},
	p:  Params{BuildFn: buildColorSlow240x240Overview},
}

// buildColorSlow240x240Overview builds the color-slow-240x240-overview style with the overview layout.
func buildColorSlow240x240Overview(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(v, ctx, d)
}

var ColorSlow240x240DetailStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 240, Sub: "detail"},
	p:  Params{BuildFn: buildColorSlow240x240Detail},
}

// buildColorSlow240x240Detail builds the color-slow-240x240-detail style with the detail layout.
func buildColorSlow240x240Detail(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(v, ctx, d)
}

var ColorSlow240x240GraphStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 240, Sub: "graph"},
	p:  Params{BuildFn: buildColorSlow240x240Graph},
}

// buildColorSlow240x240Graph builds the color-slow-240x240-graph style with the graph layout.
func buildColorSlow240x240Graph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(v, ctx, d)
}

var ColorSlow240x240MinimalStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 240, Sub: "minimal"},
	p:  Params{BuildFn: buildColorSlow240x240Minimal},
}

// buildColorSlow240x240Minimal builds the color-slow-240x240-minimal style with the minimal layout.
func buildColorSlow240x240Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var ColorFast240x240OverviewStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 240, Sub: "overview"},
	p:  Params{BuildFn: buildColorFast240x240Overview},
}

// buildColorFast240x240Overview builds the color-fast-240x240-overview style with the overview layout.
func buildColorFast240x240Overview(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(v, ctx, d)
}

var ColorFast240x240TimegraphStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 240, Sub: "timegraph"},
	p:  Params{BuildFn: buildColorFast240x240Timegraph},
}

// buildColorFast240x240Timegraph builds the color-fast-240x240-timegraph style with the timegraph layout.
func buildColorFast240x240Timegraph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildTimegraphStyle(v, ctx, d)
}

var ColorFast240x240DetailStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 240, Sub: "detail"},
	p:  Params{BuildFn: buildColorFast240x240Detail},
}

// buildColorFast240x240Detail builds the color-fast-240x240-detail style with the detail layout.
func buildColorFast240x240Detail(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(v, ctx, d)
}

var ColorFast240x240GraphStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 240, Sub: "graph"},
	p:  Params{BuildFn: buildColorFast240x240Graph},
}

// buildColorFast240x240Graph builds the color-fast-240x240-graph style with the graph layout.
func buildColorFast240x240Graph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(v, ctx, d)
}

var ColorFast240x240MinimalStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 240, Sub: "minimal"},
	p:  Params{BuildFn: buildColorFast240x240Minimal},
}

// buildColorFast240x240Minimal builds the color-fast-240x240-minimal style with the minimal layout.
func buildColorFast240x240Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var MonoSlow240x240FansStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 240, Sub: "fans"},
	p:  Params{BuildFn: buildMonoSlow240x240Fans},
}

// buildMonoSlow240x240Fans builds the mono-slow-240x240-fans style with the fans layout.
func buildMonoSlow240x240Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var GrayscaleSlow240x240FansStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 240, Sub: "fans"},
	p:  Params{BuildFn: buildGrayscaleSlow240x240Fans},
}

// buildGrayscaleSlow240x240Fans builds the grayscale-slow-240x240-fans style with the fans layout.
func buildGrayscaleSlow240x240Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var GrayscaleFast240x240FansStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 240, Sub: "fans"},
	p:  Params{BuildFn: buildGrayscaleFast240x240Fans},
}

// buildGrayscaleFast240x240Fans builds the grayscale-fast-240x240-fans style with the fans layout.
func buildGrayscaleFast240x240Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var ColorSlow240x240FansStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 240, Sub: "fans"},
	p:  Params{BuildFn: buildColorSlow240x240Fans},
}

// buildColorSlow240x240Fans builds the color-slow-240x240-fans style with the fans layout.
func buildColorSlow240x240Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var ColorFast240x240FansStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 240, Sub: "fans"},
	p:  Params{BuildFn: buildColorFast240x240Fans},
}

// buildColorFast240x240Fans builds the color-fast-240x240-fans style with the fans layout.
func buildColorFast240x240Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}
