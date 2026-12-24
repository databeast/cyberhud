package styles

import (
	"github.com/databeast/cyberhud/displaymodes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
)

// Thermal style declarations for 160x80 panels.

var MonoSlow160x80OverviewStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 160, H: 80, Sub: "overview"},
	p:  Params{BuildFn: buildMonoSlow160x80Overview},
}

// buildMonoSlow160x80Overview builds the mono-slow-160x80-overview style with the overview layout.
func buildMonoSlow160x80Overview(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(v, ctx, d)
}

var MonoSlow160x80DetailStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 160, H: 80, Sub: "detail"},
	p:  Params{BuildFn: buildMonoSlow160x80Detail},
}

// buildMonoSlow160x80Detail builds the mono-slow-160x80-detail style with the detail layout.
func buildMonoSlow160x80Detail(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(v, ctx, d)
}

var MonoSlow160x80GraphStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 160, H: 80, Sub: "graph"},
	p:  Params{BuildFn: buildMonoSlow160x80Graph},
}

// buildMonoSlow160x80Graph builds the mono-slow-160x80-graph style with the graph layout.
func buildMonoSlow160x80Graph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(v, ctx, d)
}

var MonoSlow160x80MinimalStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 160, H: 80, Sub: "minimal"},
	p:  Params{BuildFn: buildMonoSlow160x80Minimal},
}

// buildMonoSlow160x80Minimal builds the mono-slow-160x80-minimal style with the minimal layout.
func buildMonoSlow160x80Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var GrayscaleSlow160x80OverviewStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 160, H: 80, Sub: "overview"},
	p:  Params{BuildFn: buildGrayscaleSlow160x80Overview},
}

// buildGrayscaleSlow160x80Overview builds the grayscale-slow-160x80-overview style with the overview layout.
func buildGrayscaleSlow160x80Overview(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(v, ctx, d)
}

var GrayscaleSlow160x80DetailStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 160, H: 80, Sub: "detail"},
	p:  Params{BuildFn: buildGrayscaleSlow160x80Detail},
}

// buildGrayscaleSlow160x80Detail builds the grayscale-slow-160x80-detail style with the detail layout.
func buildGrayscaleSlow160x80Detail(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(v, ctx, d)
}

var GrayscaleSlow160x80GraphStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 160, H: 80, Sub: "graph"},
	p:  Params{BuildFn: buildGrayscaleSlow160x80Graph},
}

// buildGrayscaleSlow160x80Graph builds the grayscale-slow-160x80-graph style with the graph layout.
func buildGrayscaleSlow160x80Graph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(v, ctx, d)
}

var GrayscaleSlow160x80MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 160, H: 80, Sub: "minimal"},
	p:  Params{BuildFn: buildGrayscaleSlow160x80Minimal},
}

// buildGrayscaleSlow160x80Minimal builds the grayscale-slow-160x80-minimal style with the minimal layout.
func buildGrayscaleSlow160x80Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var GrayscaleFast160x80OverviewStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 160, H: 80, Sub: "overview"},
	p:  Params{BuildFn: buildGrayscaleFast160x80Overview},
}

// buildGrayscaleFast160x80Overview builds the grayscale-fast-160x80-overview style with the overview layout.
func buildGrayscaleFast160x80Overview(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(v, ctx, d)
}

var GrayscaleFast160x80TimegraphStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 160, H: 80, Sub: "timegraph"},
	p:  Params{BuildFn: buildGrayscaleFast160x80Timegraph},
}

// buildGrayscaleFast160x80Timegraph builds the grayscale-fast-160x80-timegraph style with the timegraph layout.
func buildGrayscaleFast160x80Timegraph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildTimegraphStyle(v, ctx, d)
}

var GrayscaleFast160x80DetailStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 160, H: 80, Sub: "detail"},
	p:  Params{BuildFn: buildGrayscaleFast160x80Detail},
}

// buildGrayscaleFast160x80Detail builds the grayscale-fast-160x80-detail style with the detail layout.
func buildGrayscaleFast160x80Detail(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(v, ctx, d)
}

var GrayscaleFast160x80GraphStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 160, H: 80, Sub: "graph"},
	p:  Params{BuildFn: buildGrayscaleFast160x80Graph},
}

// buildGrayscaleFast160x80Graph builds the grayscale-fast-160x80-graph style with the graph layout.
func buildGrayscaleFast160x80Graph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(v, ctx, d)
}

var GrayscaleFast160x80MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 160, H: 80, Sub: "minimal"},
	p:  Params{BuildFn: buildGrayscaleFast160x80Minimal},
}

// buildGrayscaleFast160x80Minimal builds the grayscale-fast-160x80-minimal style with the minimal layout.
func buildGrayscaleFast160x80Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var ColorSlow160x80OverviewStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 160, H: 80, Sub: "overview"},
	p:  Params{BuildFn: buildColorSlow160x80Overview},
}

// buildColorSlow160x80Overview builds the color-slow-160x80-overview style with the overview layout.
func buildColorSlow160x80Overview(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(v, ctx, d)
}

var ColorSlow160x80DetailStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 160, H: 80, Sub: "detail"},
	p:  Params{BuildFn: buildColorSlow160x80Detail},
}

// buildColorSlow160x80Detail builds the color-slow-160x80-detail style with the detail layout.
func buildColorSlow160x80Detail(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(v, ctx, d)
}

var ColorSlow160x80GraphStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 160, H: 80, Sub: "graph"},
	p:  Params{BuildFn: buildColorSlow160x80Graph},
}

// buildColorSlow160x80Graph builds the color-slow-160x80-graph style with the graph layout.
func buildColorSlow160x80Graph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(v, ctx, d)
}

var ColorSlow160x80MinimalStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 160, H: 80, Sub: "minimal"},
	p:  Params{BuildFn: buildColorSlow160x80Minimal},
}

// buildColorSlow160x80Minimal builds the color-slow-160x80-minimal style with the minimal layout.
func buildColorSlow160x80Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var ColorFast160x80OverviewStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 160, H: 80, Sub: "overview"},
	p:  Params{BuildFn: buildColorFast160x80Overview},
}

// buildColorFast160x80Overview builds the color-fast-160x80-overview style with the overview layout.
func buildColorFast160x80Overview(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(v, ctx, d)
}

var ColorFast160x80TimegraphStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 160, H: 80, Sub: "timegraph"},
	p:  Params{BuildFn: buildColorFast160x80Timegraph},
}

// buildColorFast160x80Timegraph builds the color-fast-160x80-timegraph style with the timegraph layout.
func buildColorFast160x80Timegraph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildTimegraphStyle(v, ctx, d)
}

var ColorFast160x80DetailStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 160, H: 80, Sub: "detail"},
	p:  Params{BuildFn: buildColorFast160x80Detail},
}

// buildColorFast160x80Detail builds the color-fast-160x80-detail style with the detail layout.
func buildColorFast160x80Detail(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(v, ctx, d)
}

var ColorFast160x80GraphStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 160, H: 80, Sub: "graph"},
	p:  Params{BuildFn: buildColorFast160x80Graph},
}

// buildColorFast160x80Graph builds the color-fast-160x80-graph style with the graph layout.
func buildColorFast160x80Graph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(v, ctx, d)
}

var ColorFast160x80MinimalStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 160, H: 80, Sub: "minimal"},
	p:  Params{BuildFn: buildColorFast160x80Minimal},
}

// buildColorFast160x80Minimal builds the color-fast-160x80-minimal style with the minimal layout.
func buildColorFast160x80Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var MonoSlow160x80CompactStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 160, H: 80, Sub: "compact"},
	p:  Params{BuildFn: buildMonoSlow160x80Compact},
}

// buildMonoSlow160x80Compact builds the mono-slow-160x80-compact style with the compact layout.
func buildMonoSlow160x80Compact(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(v, ctx, d)
}

var GrayscaleSlow160x80CompactStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 160, H: 80, Sub: "compact"},
	p:  Params{BuildFn: buildGrayscaleSlow160x80Compact},
}

// buildGrayscaleSlow160x80Compact builds the grayscale-slow-160x80-compact style with the compact layout.
func buildGrayscaleSlow160x80Compact(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(v, ctx, d)
}

var GrayscaleFast160x80CompactStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 160, H: 80, Sub: "compact"},
	p:  Params{BuildFn: buildGrayscaleFast160x80Compact},
}

// buildGrayscaleFast160x80Compact builds the grayscale-fast-160x80-compact style with the compact layout.
func buildGrayscaleFast160x80Compact(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(v, ctx, d)
}

var ColorSlow160x80CompactStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 160, H: 80, Sub: "compact"},
	p:  Params{BuildFn: buildColorSlow160x80Compact},
}

// buildColorSlow160x80Compact builds the color-slow-160x80-compact style with the compact layout.
func buildColorSlow160x80Compact(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(v, ctx, d)
}

var ColorFast160x80CompactStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 160, H: 80, Sub: "compact"},
	p:  Params{BuildFn: buildColorFast160x80Compact},
}

// buildColorFast160x80Compact builds the color-fast-160x80-compact style with the compact layout.
func buildColorFast160x80Compact(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(v, ctx, d)
}

var MonoSlow160x80FansStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 160, H: 80, Sub: "fans"},
	p:  Params{BuildFn: buildMonoSlow160x80Fans},
}

// buildMonoSlow160x80Fans builds the mono-slow-160x80-fans style with the fans layout.
func buildMonoSlow160x80Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var GrayscaleSlow160x80FansStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 160, H: 80, Sub: "fans"},
	p:  Params{BuildFn: buildGrayscaleSlow160x80Fans},
}

// buildGrayscaleSlow160x80Fans builds the grayscale-slow-160x80-fans style with the fans layout.
func buildGrayscaleSlow160x80Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var GrayscaleFast160x80FansStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 160, H: 80, Sub: "fans"},
	p:  Params{BuildFn: buildGrayscaleFast160x80Fans},
}

// buildGrayscaleFast160x80Fans builds the grayscale-fast-160x80-fans style with the fans layout.
func buildGrayscaleFast160x80Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var ColorSlow160x80FansStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 160, H: 80, Sub: "fans"},
	p:  Params{BuildFn: buildColorSlow160x80Fans},
}

// buildColorSlow160x80Fans builds the color-slow-160x80-fans style with the fans layout.
func buildColorSlow160x80Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var ColorFast160x80FansStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 160, H: 80, Sub: "fans"},
	p:  Params{BuildFn: buildColorFast160x80Fans},
}

// buildColorFast160x80Fans builds the color-fast-160x80-fans style with the fans layout.
func buildColorFast160x80Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}
