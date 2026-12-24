package styles

import (
	"github.com/databeast/cyberhud/displaymodes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
)

// Thermal style declarations for 800x480 panels.

var MonoSlow800x480OverviewStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 800, H: 480, Sub: "overview"},
	p:  Params{BuildFn: buildMonoSlow800x480Overview},
}

// buildMonoSlow800x480Overview builds the mono-slow-800x480-overview style with the overview layout.
func buildMonoSlow800x480Overview(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(v, ctx, d)
}

var MonoSlow800x480DetailStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 800, H: 480, Sub: "detail"},
	p:  Params{BuildFn: buildMonoSlow800x480Detail},
}

// buildMonoSlow800x480Detail builds the mono-slow-800x480-detail style with the detail layout.
func buildMonoSlow800x480Detail(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(v, ctx, d)
}

var MonoSlow800x480GraphStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 800, H: 480, Sub: "graph"},
	p:  Params{BuildFn: buildMonoSlow800x480Graph},
}

// buildMonoSlow800x480Graph builds the mono-slow-800x480-graph style with the graph layout.
func buildMonoSlow800x480Graph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(v, ctx, d)
}

var MonoSlow800x480MinimalStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 800, H: 480, Sub: "minimal"},
	p:  Params{BuildFn: buildMonoSlow800x480Minimal},
}

// buildMonoSlow800x480Minimal builds the mono-slow-800x480-minimal style with the minimal layout.
func buildMonoSlow800x480Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var GrayscaleSlow800x480OverviewStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 800, H: 480, Sub: "overview"},
	p:  Params{BuildFn: buildGrayscaleSlow800x480Overview},
}

// buildGrayscaleSlow800x480Overview builds the grayscale-slow-800x480-overview style with the overview layout.
func buildGrayscaleSlow800x480Overview(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(v, ctx, d)
}

var GrayscaleSlow800x480DetailStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 800, H: 480, Sub: "detail"},
	p:  Params{BuildFn: buildGrayscaleSlow800x480Detail},
}

// buildGrayscaleSlow800x480Detail builds the grayscale-slow-800x480-detail style with the detail layout.
func buildGrayscaleSlow800x480Detail(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(v, ctx, d)
}

var GrayscaleSlow800x480GraphStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 800, H: 480, Sub: "graph"},
	p:  Params{BuildFn: buildGrayscaleSlow800x480Graph},
}

// buildGrayscaleSlow800x480Graph builds the grayscale-slow-800x480-graph style with the graph layout.
func buildGrayscaleSlow800x480Graph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(v, ctx, d)
}

var GrayscaleSlow800x480MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 800, H: 480, Sub: "minimal"},
	p:  Params{BuildFn: buildGrayscaleSlow800x480Minimal},
}

// buildGrayscaleSlow800x480Minimal builds the grayscale-slow-800x480-minimal style with the minimal layout.
func buildGrayscaleSlow800x480Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var GrayscaleFast800x480OverviewStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 800, H: 480, Sub: "overview"},
	p:  Params{BuildFn: buildGrayscaleFast800x480Overview},
}

// buildGrayscaleFast800x480Overview builds the grayscale-fast-800x480-overview style with the overview layout.
func buildGrayscaleFast800x480Overview(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(v, ctx, d)
}

var GrayscaleFast800x480TimegraphStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 800, H: 480, Sub: "timegraph"},
	p:  Params{BuildFn: buildGrayscaleFast800x480Timegraph},
}

// buildGrayscaleFast800x480Timegraph builds the grayscale-fast-800x480-timegraph style with the timegraph layout.
func buildGrayscaleFast800x480Timegraph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildTimegraphStyle(v, ctx, d)
}

var GrayscaleFast800x480DetailStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 800, H: 480, Sub: "detail"},
	p:  Params{BuildFn: buildGrayscaleFast800x480Detail},
}

// buildGrayscaleFast800x480Detail builds the grayscale-fast-800x480-detail style with the detail layout.
func buildGrayscaleFast800x480Detail(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(v, ctx, d)
}

var GrayscaleFast800x480GraphStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 800, H: 480, Sub: "graph"},
	p:  Params{BuildFn: buildGrayscaleFast800x480Graph},
}

// buildGrayscaleFast800x480Graph builds the grayscale-fast-800x480-graph style with the graph layout.
func buildGrayscaleFast800x480Graph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(v, ctx, d)
}

var GrayscaleFast800x480MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 800, H: 480, Sub: "minimal"},
	p:  Params{BuildFn: buildGrayscaleFast800x480Minimal},
}

// buildGrayscaleFast800x480Minimal builds the grayscale-fast-800x480-minimal style with the minimal layout.
func buildGrayscaleFast800x480Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var ColorSlow800x480OverviewStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 800, H: 480, Sub: "overview"},
	p:  Params{BuildFn: buildColorSlow800x480Overview},
}

// buildColorSlow800x480Overview builds the color-slow-800x480-overview style with the overview layout.
func buildColorSlow800x480Overview(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(v, ctx, d)
}

var ColorSlow800x480DetailStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 800, H: 480, Sub: "detail"},
	p:  Params{BuildFn: buildColorSlow800x480Detail},
}

// buildColorSlow800x480Detail builds the color-slow-800x480-detail style with the detail layout.
func buildColorSlow800x480Detail(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(v, ctx, d)
}

var ColorSlow800x480GraphStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 800, H: 480, Sub: "graph"},
	p:  Params{BuildFn: buildColorSlow800x480Graph},
}

// buildColorSlow800x480Graph builds the color-slow-800x480-graph style with the graph layout.
func buildColorSlow800x480Graph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(v, ctx, d)
}

var ColorSlow800x480MinimalStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 800, H: 480, Sub: "minimal"},
	p:  Params{BuildFn: buildColorSlow800x480Minimal},
}

// buildColorSlow800x480Minimal builds the color-slow-800x480-minimal style with the minimal layout.
func buildColorSlow800x480Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var ColorFast800x480OverviewStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 800, H: 480, Sub: "overview"},
	p:  Params{BuildFn: buildColorFast800x480Overview},
}

// buildColorFast800x480Overview builds the color-fast-800x480-overview style with the overview layout.
func buildColorFast800x480Overview(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(v, ctx, d)
}

var ColorFast800x480TimegraphStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 800, H: 480, Sub: "timegraph"},
	p:  Params{BuildFn: buildColorFast800x480Timegraph},
}

// buildColorFast800x480Timegraph builds the color-fast-800x480-timegraph style with the timegraph layout.
func buildColorFast800x480Timegraph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildTimegraphStyle(v, ctx, d)
}

var ColorFast800x480DetailStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 800, H: 480, Sub: "detail"},
	p:  Params{BuildFn: buildColorFast800x480Detail},
}

// buildColorFast800x480Detail builds the color-fast-800x480-detail style with the detail layout.
func buildColorFast800x480Detail(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(v, ctx, d)
}

var ColorFast800x480GraphStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 800, H: 480, Sub: "graph"},
	p:  Params{BuildFn: buildColorFast800x480Graph},
}

// buildColorFast800x480Graph builds the color-fast-800x480-graph style with the graph layout.
func buildColorFast800x480Graph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(v, ctx, d)
}

var ColorFast800x480MinimalStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 800, H: 480, Sub: "minimal"},
	p:  Params{BuildFn: buildColorFast800x480Minimal},
}

// buildColorFast800x480Minimal builds the color-fast-800x480-minimal style with the minimal layout.
func buildColorFast800x480Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var MonoSlow800x480FansStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 800, H: 480, Sub: "fans"},
	p:  Params{BuildFn: buildMonoSlow800x480Fans},
}

// buildMonoSlow800x480Fans builds the mono-slow-800x480-fans style with the fans layout.
func buildMonoSlow800x480Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var GrayscaleSlow800x480FansStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 800, H: 480, Sub: "fans"},
	p:  Params{BuildFn: buildGrayscaleSlow800x480Fans},
}

// buildGrayscaleSlow800x480Fans builds the grayscale-slow-800x480-fans style with the fans layout.
func buildGrayscaleSlow800x480Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var GrayscaleFast800x480FansStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 800, H: 480, Sub: "fans"},
	p:  Params{BuildFn: buildGrayscaleFast800x480Fans},
}

// buildGrayscaleFast800x480Fans builds the grayscale-fast-800x480-fans style with the fans layout.
func buildGrayscaleFast800x480Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var ColorSlow800x480FansStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 800, H: 480, Sub: "fans"},
	p:  Params{BuildFn: buildColorSlow800x480Fans},
}

// buildColorSlow800x480Fans builds the color-slow-800x480-fans style with the fans layout.
func buildColorSlow800x480Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var ColorFast800x480FansStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 800, H: 480, Sub: "fans"},
	p:  Params{BuildFn: buildColorFast800x480Fans},
}

// buildColorFast800x480Fans builds the color-fast-800x480-fans style with the fans layout.
func buildColorFast800x480Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}
