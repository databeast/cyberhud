package styles

import (
	"github.com/databeast/cyberhud/displaymodes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
)

// Thermal style declarations for 128x128 panels.

var MonoSlow128x128OverviewStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 128, Sub: "overview"},
	p:  Params{BuildFn: buildMonoSlow128x128Overview},
}

// buildMonoSlow128x128Overview builds the mono-slow-128x128-overview style with the overview layout.
func buildMonoSlow128x128Overview(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(v, ctx, d)
}

var MonoSlow128x128DetailStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 128, Sub: "detail"},
	p:  Params{BuildFn: buildMonoSlow128x128Detail},
}

// buildMonoSlow128x128Detail builds the mono-slow-128x128-detail style with the detail layout.
func buildMonoSlow128x128Detail(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(v, ctx, d)
}

var MonoSlow128x128GraphStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 128, Sub: "graph"},
	p:  Params{BuildFn: buildMonoSlow128x128Graph},
}

// buildMonoSlow128x128Graph builds the mono-slow-128x128-graph style with the graph layout.
func buildMonoSlow128x128Graph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(v, ctx, d)
}

var MonoSlow128x128MinimalStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 128, Sub: "minimal"},
	p:  Params{BuildFn: buildMonoSlow128x128Minimal},
}

// buildMonoSlow128x128Minimal builds the mono-slow-128x128-minimal style with the minimal layout.
func buildMonoSlow128x128Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var MonoFast128x128OverviewStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 128, Sub: "overview"},
	p:  Params{BuildFn: buildMonoFast128x128Overview},
}

// buildMonoFast128x128Overview builds the mono-fast-128x128-overview style with the overview layout.
func buildMonoFast128x128Overview(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(v, ctx, d)
}

var MonoFast128x128DetailStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 128, Sub: "detail"},
	p:  Params{BuildFn: buildMonoFast128x128Detail},
}

// buildMonoFast128x128Detail builds the mono-fast-128x128-detail style with the detail layout.
func buildMonoFast128x128Detail(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(v, ctx, d)
}

var MonoFast128x128TimegraphStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 128, Sub: "timegraph"},
	p:  Params{BuildFn: buildMonoFast128x128Timegraph},
}

// buildMonoFast128x128Timegraph builds the mono-fast-128x128-timegraph style with the timegraph layout.
func buildMonoFast128x128Timegraph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildTimegraphStyle(v, ctx, d)
}

var MonoFast128x128GraphStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 128, Sub: "graph"},
	p:  Params{BuildFn: buildMonoFast128x128Graph},
}

// buildMonoFast128x128Graph builds the mono-fast-128x128-graph style with the graph layout.
func buildMonoFast128x128Graph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(v, ctx, d)
}

var MonoFast128x128MinimalStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 128, Sub: "minimal"},
	p:  Params{BuildFn: buildMonoFast128x128Minimal},
}

// buildMonoFast128x128Minimal builds the mono-fast-128x128-minimal style with the minimal layout.
func buildMonoFast128x128Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var GrayscaleSlow128x128OverviewStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 128, Sub: "overview"},
	p:  Params{BuildFn: buildGrayscaleSlow128x128Overview},
}

// buildGrayscaleSlow128x128Overview builds the grayscale-slow-128x128-overview style with the overview layout.
func buildGrayscaleSlow128x128Overview(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(v, ctx, d)
}

var GrayscaleSlow128x128DetailStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 128, Sub: "detail"},
	p:  Params{BuildFn: buildGrayscaleSlow128x128Detail},
}

// buildGrayscaleSlow128x128Detail builds the grayscale-slow-128x128-detail style with the detail layout.
func buildGrayscaleSlow128x128Detail(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(v, ctx, d)
}

var GrayscaleSlow128x128GraphStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 128, Sub: "graph"},
	p:  Params{BuildFn: buildGrayscaleSlow128x128Graph},
}

// buildGrayscaleSlow128x128Graph builds the grayscale-slow-128x128-graph style with the graph layout.
func buildGrayscaleSlow128x128Graph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(v, ctx, d)
}

var GrayscaleSlow128x128MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 128, Sub: "minimal"},
	p:  Params{BuildFn: buildGrayscaleSlow128x128Minimal},
}

// buildGrayscaleSlow128x128Minimal builds the grayscale-slow-128x128-minimal style with the minimal layout.
func buildGrayscaleSlow128x128Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var GrayscaleFast128x128OverviewStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 128, Sub: "overview"},
	p:  Params{BuildFn: buildGrayscaleFast128x128Overview},
}

// buildGrayscaleFast128x128Overview builds the grayscale-fast-128x128-overview style with the overview layout.
func buildGrayscaleFast128x128Overview(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(v, ctx, d)
}

var GrayscaleFast128x128TimegraphStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 128, Sub: "timegraph"},
	p:  Params{BuildFn: buildGrayscaleFast128x128Timegraph},
}

// buildGrayscaleFast128x128Timegraph builds the grayscale-fast-128x128-timegraph style with the timegraph layout.
func buildGrayscaleFast128x128Timegraph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildTimegraphStyle(v, ctx, d)
}

var GrayscaleFast128x128DetailStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 128, Sub: "detail"},
	p:  Params{BuildFn: buildGrayscaleFast128x128Detail},
}

// buildGrayscaleFast128x128Detail builds the grayscale-fast-128x128-detail style with the detail layout.
func buildGrayscaleFast128x128Detail(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(v, ctx, d)
}

var GrayscaleFast128x128GraphStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 128, Sub: "graph"},
	p:  Params{BuildFn: buildGrayscaleFast128x128Graph},
}

// buildGrayscaleFast128x128Graph builds the grayscale-fast-128x128-graph style with the graph layout.
func buildGrayscaleFast128x128Graph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(v, ctx, d)
}

var GrayscaleFast128x128MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 128, Sub: "minimal"},
	p:  Params{BuildFn: buildGrayscaleFast128x128Minimal},
}

// buildGrayscaleFast128x128Minimal builds the grayscale-fast-128x128-minimal style with the minimal layout.
func buildGrayscaleFast128x128Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var ColorSlow128x128OverviewStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 128, Sub: "overview"},
	p:  Params{BuildFn: buildColorSlow128x128Overview},
}

// buildColorSlow128x128Overview builds the color-slow-128x128-overview style with the overview layout.
func buildColorSlow128x128Overview(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(v, ctx, d)
}

var ColorSlow128x128DetailStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 128, Sub: "detail"},
	p:  Params{BuildFn: buildColorSlow128x128Detail},
}

// buildColorSlow128x128Detail builds the color-slow-128x128-detail style with the detail layout.
func buildColorSlow128x128Detail(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(v, ctx, d)
}

var ColorSlow128x128GraphStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 128, Sub: "graph"},
	p:  Params{BuildFn: buildColorSlow128x128Graph},
}

// buildColorSlow128x128Graph builds the color-slow-128x128-graph style with the graph layout.
func buildColorSlow128x128Graph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(v, ctx, d)
}

var ColorSlow128x128MinimalStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 128, Sub: "minimal"},
	p:  Params{BuildFn: buildColorSlow128x128Minimal},
}

// buildColorSlow128x128Minimal builds the color-slow-128x128-minimal style with the minimal layout.
func buildColorSlow128x128Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var ColorFast128x128OverviewStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 128, Sub: "overview"},
	p:  Params{BuildFn: buildColorFast128x128Overview},
}

// buildColorFast128x128Overview builds the color-fast-128x128-overview style with the overview layout.
func buildColorFast128x128Overview(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(v, ctx, d)
}

var ColorFast128x128TimegraphStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 128, Sub: "timegraph"},
	p:  Params{BuildFn: buildColorFast128x128Timegraph},
}

// buildColorFast128x128Timegraph builds the color-fast-128x128-timegraph style with the timegraph layout.
func buildColorFast128x128Timegraph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildTimegraphStyle(v, ctx, d)
}

var ColorFast128x128DetailStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 128, Sub: "detail"},
	p:  Params{BuildFn: buildColorFast128x128Detail},
}

// buildColorFast128x128Detail builds the color-fast-128x128-detail style with the detail layout.
func buildColorFast128x128Detail(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(v, ctx, d)
}

var ColorFast128x128GraphStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 128, Sub: "graph"},
	p:  Params{BuildFn: buildColorFast128x128Graph},
}

// buildColorFast128x128Graph builds the color-fast-128x128-graph style with the graph layout.
func buildColorFast128x128Graph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(v, ctx, d)
}

var ColorFast128x128MinimalStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 128, Sub: "minimal"},
	p:  Params{BuildFn: buildColorFast128x128Minimal},
}

// buildColorFast128x128Minimal builds the color-fast-128x128-minimal style with the minimal layout.
func buildColorFast128x128Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var MonoSlow128x128CompactStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 128, Sub: "compact"},
	p:  Params{BuildFn: buildMonoSlow128x128Compact},
}

// buildMonoSlow128x128Compact builds the mono-slow-128x128-compact style with the compact layout.
func buildMonoSlow128x128Compact(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(v, ctx, d)
}

var MonoFast128x128CompactStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 128, Sub: "compact"},
	p:  Params{BuildFn: buildMonoFast128x128Compact},
}

// buildMonoFast128x128Compact builds the mono-fast-128x128-compact style with the compact layout.
func buildMonoFast128x128Compact(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(v, ctx, d)
}

var GrayscaleSlow128x128CompactStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 128, Sub: "compact"},
	p:  Params{BuildFn: buildGrayscaleSlow128x128Compact},
}

// buildGrayscaleSlow128x128Compact builds the grayscale-slow-128x128-compact style with the compact layout.
func buildGrayscaleSlow128x128Compact(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(v, ctx, d)
}

var GrayscaleFast128x128CompactStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 128, Sub: "compact"},
	p:  Params{BuildFn: buildGrayscaleFast128x128Compact},
}

// buildGrayscaleFast128x128Compact builds the grayscale-fast-128x128-compact style with the compact layout.
func buildGrayscaleFast128x128Compact(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(v, ctx, d)
}

var ColorSlow128x128CompactStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 128, Sub: "compact"},
	p:  Params{BuildFn: buildColorSlow128x128Compact},
}

// buildColorSlow128x128Compact builds the color-slow-128x128-compact style with the compact layout.
func buildColorSlow128x128Compact(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(v, ctx, d)
}

var ColorFast128x128CompactStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 128, Sub: "compact"},
	p:  Params{BuildFn: buildColorFast128x128Compact},
}

// buildColorFast128x128Compact builds the color-fast-128x128-compact style with the compact layout.
func buildColorFast128x128Compact(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(v, ctx, d)
}

var MonoSlow128x128FansStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 128, Sub: "fans"},
	p:  Params{BuildFn: buildMonoSlow128x128Fans},
}

// buildMonoSlow128x128Fans builds the mono-slow-128x128-fans style with the fans layout.
func buildMonoSlow128x128Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var MonoFast128x128FansStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 128, Sub: "fans"},
	p:  Params{BuildFn: buildMonoFast128x128Fans},
}

// buildMonoFast128x128Fans builds the mono-fast-128x128-fans style with the fans layout.
func buildMonoFast128x128Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var GrayscaleSlow128x128FansStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 128, Sub: "fans"},
	p:  Params{BuildFn: buildGrayscaleSlow128x128Fans},
}

// buildGrayscaleSlow128x128Fans builds the grayscale-slow-128x128-fans style with the fans layout.
func buildGrayscaleSlow128x128Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var GrayscaleFast128x128FansStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 128, Sub: "fans"},
	p:  Params{BuildFn: buildGrayscaleFast128x128Fans},
}

// buildGrayscaleFast128x128Fans builds the grayscale-fast-128x128-fans style with the fans layout.
func buildGrayscaleFast128x128Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var ColorSlow128x128FansStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 128, Sub: "fans"},
	p:  Params{BuildFn: buildColorSlow128x128Fans},
}

// buildColorSlow128x128Fans builds the color-slow-128x128-fans style with the fans layout.
func buildColorSlow128x128Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var ColorFast128x128FansStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 128, Sub: "fans"},
	p:  Params{BuildFn: buildColorFast128x128Fans},
}

// buildColorFast128x128Fans builds the color-fast-128x128-fans style with the fans layout.
func buildColorFast128x128Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}
