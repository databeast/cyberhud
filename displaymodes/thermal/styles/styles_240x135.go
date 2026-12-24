package styles

import (
	"github.com/databeast/cyberhud/displaymodes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
)

// Thermal style declarations for 240x135 panels.

var MonoSlow240x135OverviewStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 135, Sub: "overview"},
	p:  Params{BuildFn: buildMonoSlow240x135Overview},
}

// buildMonoSlow240x135Overview builds the mono-slow-240x135-overview style with the overview layout.
func buildMonoSlow240x135Overview(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(v, ctx, d)
}

var MonoSlow240x135DetailStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 135, Sub: "detail"},
	p:  Params{BuildFn: buildMonoSlow240x135Detail},
}

// buildMonoSlow240x135Detail builds the mono-slow-240x135-detail style with the detail layout.
func buildMonoSlow240x135Detail(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(v, ctx, d)
}

var MonoSlow240x135GraphStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 135, Sub: "graph"},
	p:  Params{BuildFn: buildMonoSlow240x135Graph},
}

// buildMonoSlow240x135Graph builds the mono-slow-240x135-graph style with the graph layout.
func buildMonoSlow240x135Graph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(v, ctx, d)
}

var MonoSlow240x135MinimalStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 135, Sub: "minimal"},
	p:  Params{BuildFn: buildMonoSlow240x135Minimal},
}

// buildMonoSlow240x135Minimal builds the mono-slow-240x135-minimal style with the minimal layout.
func buildMonoSlow240x135Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var GrayscaleSlow240x135OverviewStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 135, Sub: "overview"},
	p:  Params{BuildFn: buildGrayscaleSlow240x135Overview},
}

// buildGrayscaleSlow240x135Overview builds the grayscale-slow-240x135-overview style with the overview layout.
func buildGrayscaleSlow240x135Overview(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(v, ctx, d)
}

var GrayscaleSlow240x135DetailStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 135, Sub: "detail"},
	p:  Params{BuildFn: buildGrayscaleSlow240x135Detail},
}

// buildGrayscaleSlow240x135Detail builds the grayscale-slow-240x135-detail style with the detail layout.
func buildGrayscaleSlow240x135Detail(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(v, ctx, d)
}

var GrayscaleSlow240x135GraphStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 135, Sub: "graph"},
	p:  Params{BuildFn: buildGrayscaleSlow240x135Graph},
}

// buildGrayscaleSlow240x135Graph builds the grayscale-slow-240x135-graph style with the graph layout.
func buildGrayscaleSlow240x135Graph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(v, ctx, d)
}

var GrayscaleSlow240x135MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 135, Sub: "minimal"},
	p:  Params{BuildFn: buildGrayscaleSlow240x135Minimal},
}

// buildGrayscaleSlow240x135Minimal builds the grayscale-slow-240x135-minimal style with the minimal layout.
func buildGrayscaleSlow240x135Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var GrayscaleFast240x135OverviewStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 135, Sub: "overview"},
	p:  Params{BuildFn: buildGrayscaleFast240x135Overview},
}

// buildGrayscaleFast240x135Overview builds the grayscale-fast-240x135-overview style with the overview layout.
func buildGrayscaleFast240x135Overview(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(v, ctx, d)
}

var GrayscaleFast240x135TimegraphStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 135, Sub: "timegraph"},
	p:  Params{BuildFn: buildGrayscaleFast240x135Timegraph},
}

// buildGrayscaleFast240x135Timegraph builds the grayscale-fast-240x135-timegraph style with the timegraph layout.
func buildGrayscaleFast240x135Timegraph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildTimegraphStyle(v, ctx, d)
}

var GrayscaleFast240x135DetailStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 135, Sub: "detail"},
	p:  Params{BuildFn: buildGrayscaleFast240x135Detail},
}

// buildGrayscaleFast240x135Detail builds the grayscale-fast-240x135-detail style with the detail layout.
func buildGrayscaleFast240x135Detail(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(v, ctx, d)
}

var GrayscaleFast240x135GraphStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 135, Sub: "graph"},
	p:  Params{BuildFn: buildGrayscaleFast240x135Graph},
}

// buildGrayscaleFast240x135Graph builds the grayscale-fast-240x135-graph style with the graph layout.
func buildGrayscaleFast240x135Graph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(v, ctx, d)
}

var GrayscaleFast240x135MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 135, Sub: "minimal"},
	p:  Params{BuildFn: buildGrayscaleFast240x135Minimal},
}

// buildGrayscaleFast240x135Minimal builds the grayscale-fast-240x135-minimal style with the minimal layout.
func buildGrayscaleFast240x135Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var ColorSlow240x135OverviewStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 135, Sub: "overview"},
	p:  Params{BuildFn: buildColorSlow240x135Overview},
}

// buildColorSlow240x135Overview builds the color-slow-240x135-overview style with the overview layout.
func buildColorSlow240x135Overview(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(v, ctx, d)
}

var ColorSlow240x135DetailStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 135, Sub: "detail"},
	p:  Params{BuildFn: buildColorSlow240x135Detail},
}

// buildColorSlow240x135Detail builds the color-slow-240x135-detail style with the detail layout.
func buildColorSlow240x135Detail(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(v, ctx, d)
}

var ColorSlow240x135GraphStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 135, Sub: "graph"},
	p:  Params{BuildFn: buildColorSlow240x135Graph},
}

// buildColorSlow240x135Graph builds the color-slow-240x135-graph style with the graph layout.
func buildColorSlow240x135Graph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(v, ctx, d)
}

var ColorSlow240x135MinimalStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 135, Sub: "minimal"},
	p:  Params{BuildFn: buildColorSlow240x135Minimal},
}

// buildColorSlow240x135Minimal builds the color-slow-240x135-minimal style with the minimal layout.
func buildColorSlow240x135Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var ColorFast240x135OverviewStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 135, Sub: "overview"},
	p:  Params{BuildFn: buildColorFast240x135Overview},
}

// buildColorFast240x135Overview builds the color-fast-240x135-overview style with the overview layout.
func buildColorFast240x135Overview(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(v, ctx, d)
}

var ColorFast240x135TimegraphStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 135, Sub: "timegraph"},
	p:  Params{BuildFn: buildColorFast240x135Timegraph},
}

// buildColorFast240x135Timegraph builds the color-fast-240x135-timegraph style with the timegraph layout.
func buildColorFast240x135Timegraph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildTimegraphStyle(v, ctx, d)
}

var ColorFast240x135DetailStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 135, Sub: "detail"},
	p:  Params{BuildFn: buildColorFast240x135Detail},
}

// buildColorFast240x135Detail builds the color-fast-240x135-detail style with the detail layout.
func buildColorFast240x135Detail(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(v, ctx, d)
}

var ColorFast240x135GraphStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 135, Sub: "graph"},
	p:  Params{BuildFn: buildColorFast240x135Graph},
}

// buildColorFast240x135Graph builds the color-fast-240x135-graph style with the graph layout.
func buildColorFast240x135Graph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(v, ctx, d)
}

var ColorFast240x135MinimalStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 135, Sub: "minimal"},
	p:  Params{BuildFn: buildColorFast240x135Minimal},
}

// buildColorFast240x135Minimal builds the color-fast-240x135-minimal style with the minimal layout.
func buildColorFast240x135Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var MonoSlow240x135CompactStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 135, Sub: "compact"},
	p:  Params{BuildFn: buildMonoSlow240x135Compact},
}

// buildMonoSlow240x135Compact builds the mono-slow-240x135-compact style with the compact layout.
func buildMonoSlow240x135Compact(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(v, ctx, d)
}

var GrayscaleSlow240x135CompactStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 135, Sub: "compact"},
	p:  Params{BuildFn: buildGrayscaleSlow240x135Compact},
}

// buildGrayscaleSlow240x135Compact builds the grayscale-slow-240x135-compact style with the compact layout.
func buildGrayscaleSlow240x135Compact(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(v, ctx, d)
}

var GrayscaleFast240x135CompactStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 135, Sub: "compact"},
	p:  Params{BuildFn: buildGrayscaleFast240x135Compact},
}

// buildGrayscaleFast240x135Compact builds the grayscale-fast-240x135-compact style with the compact layout.
func buildGrayscaleFast240x135Compact(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(v, ctx, d)
}

var ColorSlow240x135CompactStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 135, Sub: "compact"},
	p:  Params{BuildFn: buildColorSlow240x135Compact},
}

// buildColorSlow240x135Compact builds the color-slow-240x135-compact style with the compact layout.
func buildColorSlow240x135Compact(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(v, ctx, d)
}

var ColorFast240x135CompactStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 135, Sub: "compact"},
	p:  Params{BuildFn: buildColorFast240x135Compact},
}

// buildColorFast240x135Compact builds the color-fast-240x135-compact style with the compact layout.
func buildColorFast240x135Compact(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(v, ctx, d)
}

var MonoSlow240x135FansStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 135, Sub: "fans"},
	p:  Params{BuildFn: buildMonoSlow240x135Fans},
}

// buildMonoSlow240x135Fans builds the mono-slow-240x135-fans style with the fans layout.
func buildMonoSlow240x135Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var GrayscaleSlow240x135FansStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 135, Sub: "fans"},
	p:  Params{BuildFn: buildGrayscaleSlow240x135Fans},
}

// buildGrayscaleSlow240x135Fans builds the grayscale-slow-240x135-fans style with the fans layout.
func buildGrayscaleSlow240x135Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var GrayscaleFast240x135FansStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 135, Sub: "fans"},
	p:  Params{BuildFn: buildGrayscaleFast240x135Fans},
}

// buildGrayscaleFast240x135Fans builds the grayscale-fast-240x135-fans style with the fans layout.
func buildGrayscaleFast240x135Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var ColorSlow240x135FansStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 135, Sub: "fans"},
	p:  Params{BuildFn: buildColorSlow240x135Fans},
}

// buildColorSlow240x135Fans builds the color-slow-240x135-fans style with the fans layout.
func buildColorSlow240x135Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var ColorFast240x135FansStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 135, Sub: "fans"},
	p:  Params{BuildFn: buildColorFast240x135Fans},
}

// buildColorFast240x135Fans builds the color-fast-240x135-fans style with the fans layout.
func buildColorFast240x135Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}
