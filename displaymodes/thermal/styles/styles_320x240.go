package styles

import (
	"github.com/databeast/cyberhud/displaymodes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
)

// Thermal style declarations for 320x240 panels.

var MonoSlow320x240OverviewStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 320, H: 240, Sub: "overview"},
	p:  Params{BuildFn: buildMonoSlow320x240Overview},
}

// buildMonoSlow320x240Overview builds the mono-slow-320x240-overview style with the overview layout.
func buildMonoSlow320x240Overview(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(v, ctx, d)
}

var MonoSlow320x240DetailStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 320, H: 240, Sub: "detail"},
	p:  Params{BuildFn: buildMonoSlow320x240Detail},
}

// buildMonoSlow320x240Detail builds the mono-slow-320x240-detail style with the detail layout.
func buildMonoSlow320x240Detail(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(v, ctx, d)
}

var MonoSlow320x240GraphStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 320, H: 240, Sub: "graph"},
	p:  Params{BuildFn: buildMonoSlow320x240Graph},
}

// buildMonoSlow320x240Graph builds the mono-slow-320x240-graph style with the graph layout.
func buildMonoSlow320x240Graph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(v, ctx, d)
}

var MonoSlow320x240MinimalStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 320, H: 240, Sub: "minimal"},
	p:  Params{BuildFn: buildMonoSlow320x240Minimal},
}

// buildMonoSlow320x240Minimal builds the mono-slow-320x240-minimal style with the minimal layout.
func buildMonoSlow320x240Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var GrayscaleSlow320x240OverviewStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 320, H: 240, Sub: "overview"},
	p:  Params{BuildFn: buildGrayscaleSlow320x240Overview},
}

// buildGrayscaleSlow320x240Overview builds the grayscale-slow-320x240-overview style with the overview layout.
func buildGrayscaleSlow320x240Overview(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(v, ctx, d)
}

var GrayscaleSlow320x240DetailStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 320, H: 240, Sub: "detail"},
	p:  Params{BuildFn: buildGrayscaleSlow320x240Detail},
}

// buildGrayscaleSlow320x240Detail builds the grayscale-slow-320x240-detail style with the detail layout.
func buildGrayscaleSlow320x240Detail(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(v, ctx, d)
}

var GrayscaleSlow320x240GraphStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 320, H: 240, Sub: "graph"},
	p:  Params{BuildFn: buildGrayscaleSlow320x240Graph},
}

// buildGrayscaleSlow320x240Graph builds the grayscale-slow-320x240-graph style with the graph layout.
func buildGrayscaleSlow320x240Graph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(v, ctx, d)
}

var GrayscaleSlow320x240MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 320, H: 240, Sub: "minimal"},
	p:  Params{BuildFn: buildGrayscaleSlow320x240Minimal},
}

// buildGrayscaleSlow320x240Minimal builds the grayscale-slow-320x240-minimal style with the minimal layout.
func buildGrayscaleSlow320x240Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var GrayscaleFast320x240OverviewStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 320, H: 240, Sub: "overview"},
	p:  Params{BuildFn: buildGrayscaleFast320x240Overview},
}

// buildGrayscaleFast320x240Overview builds the grayscale-fast-320x240-overview style with the overview layout.
func buildGrayscaleFast320x240Overview(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(v, ctx, d)
}

var GrayscaleFast320x240TimegraphStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 320, H: 240, Sub: "timegraph"},
	p:  Params{BuildFn: buildGrayscaleFast320x240Timegraph},
}

// buildGrayscaleFast320x240Timegraph builds the grayscale-fast-320x240-timegraph style with the timegraph layout.
func buildGrayscaleFast320x240Timegraph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildTimegraphStyle(v, ctx, d)
}

var GrayscaleFast320x240DetailStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 320, H: 240, Sub: "detail"},
	p:  Params{BuildFn: buildGrayscaleFast320x240Detail},
}

// buildGrayscaleFast320x240Detail builds the grayscale-fast-320x240-detail style with the detail layout.
func buildGrayscaleFast320x240Detail(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(v, ctx, d)
}

var GrayscaleFast320x240GraphStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 320, H: 240, Sub: "graph"},
	p:  Params{BuildFn: buildGrayscaleFast320x240Graph},
}

// buildGrayscaleFast320x240Graph builds the grayscale-fast-320x240-graph style with the graph layout.
func buildGrayscaleFast320x240Graph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(v, ctx, d)
}

var GrayscaleFast320x240MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 320, H: 240, Sub: "minimal"},
	p:  Params{BuildFn: buildGrayscaleFast320x240Minimal},
}

// buildGrayscaleFast320x240Minimal builds the grayscale-fast-320x240-minimal style with the minimal layout.
func buildGrayscaleFast320x240Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var ColorSlow320x240OverviewStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 320, H: 240, Sub: "overview"},
	p:  Params{BuildFn: buildColorSlow320x240Overview},
}

// buildColorSlow320x240Overview builds the color-slow-320x240-overview style with the overview layout.
func buildColorSlow320x240Overview(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(v, ctx, d)
}

var ColorSlow320x240DetailStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 320, H: 240, Sub: "detail"},
	p:  Params{BuildFn: buildColorSlow320x240Detail},
}

// buildColorSlow320x240Detail builds the color-slow-320x240-detail style with the detail layout.
func buildColorSlow320x240Detail(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(v, ctx, d)
}

var ColorSlow320x240GraphStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 320, H: 240, Sub: "graph"},
	p:  Params{BuildFn: buildColorSlow320x240Graph},
}

// buildColorSlow320x240Graph builds the color-slow-320x240-graph style with the graph layout.
func buildColorSlow320x240Graph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(v, ctx, d)
}

var ColorSlow320x240MinimalStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 320, H: 240, Sub: "minimal"},
	p:  Params{BuildFn: buildColorSlow320x240Minimal},
}

// buildColorSlow320x240Minimal builds the color-slow-320x240-minimal style with the minimal layout.
func buildColorSlow320x240Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var ColorFast320x240OverviewStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 320, H: 240, Sub: "overview"},
	p:  Params{BuildFn: buildColorFast320x240Overview},
}

// buildColorFast320x240Overview builds the color-fast-320x240-overview style with the overview layout.
func buildColorFast320x240Overview(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(v, ctx, d)
}

var ColorFast320x240TimegraphStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 320, H: 240, Sub: "timegraph"},
	p:  Params{BuildFn: buildColorFast320x240Timegraph},
}

// buildColorFast320x240Timegraph builds the color-fast-320x240-timegraph style with the timegraph layout.
func buildColorFast320x240Timegraph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildTimegraphStyle(v, ctx, d)
}

var ColorFast320x240DetailStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 320, H: 240, Sub: "detail"},
	p:  Params{BuildFn: buildColorFast320x240Detail},
}

// buildColorFast320x240Detail builds the color-fast-320x240-detail style with the detail layout.
func buildColorFast320x240Detail(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(v, ctx, d)
}

var ColorFast320x240GraphStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 320, H: 240, Sub: "graph"},
	p:  Params{BuildFn: buildColorFast320x240Graph},
}

// buildColorFast320x240Graph builds the color-fast-320x240-graph style with the graph layout.
func buildColorFast320x240Graph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(v, ctx, d)
}

var ColorFast320x240MinimalStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 320, H: 240, Sub: "minimal"},
	p:  Params{BuildFn: buildColorFast320x240Minimal},
}

// buildColorFast320x240Minimal builds the color-fast-320x240-minimal style with the minimal layout.
func buildColorFast320x240Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var MonoSlow320x240FansStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 320, H: 240, Sub: "fans"},
	p:  Params{BuildFn: buildMonoSlow320x240Fans},
}

// buildMonoSlow320x240Fans builds the mono-slow-320x240-fans style with the fans layout.
func buildMonoSlow320x240Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var GrayscaleSlow320x240FansStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 320, H: 240, Sub: "fans"},
	p:  Params{BuildFn: buildGrayscaleSlow320x240Fans},
}

// buildGrayscaleSlow320x240Fans builds the grayscale-slow-320x240-fans style with the fans layout.
func buildGrayscaleSlow320x240Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var GrayscaleFast320x240FansStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 320, H: 240, Sub: "fans"},
	p:  Params{BuildFn: buildGrayscaleFast320x240Fans},
}

// buildGrayscaleFast320x240Fans builds the grayscale-fast-320x240-fans style with the fans layout.
func buildGrayscaleFast320x240Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var ColorSlow320x240FansStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 320, H: 240, Sub: "fans"},
	p:  Params{BuildFn: buildColorSlow320x240Fans},
}

// buildColorSlow320x240Fans builds the color-slow-320x240-fans style with the fans layout.
func buildColorSlow320x240Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var ColorFast320x240FansStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 320, H: 240, Sub: "fans"},
	p:  Params{BuildFn: buildColorFast320x240Fans},
}

// buildColorFast320x240Fans builds the color-fast-320x240-fans style with the fans layout.
func buildColorFast320x240Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}
