package styles

import (
	"github.com/databeast/cyberhud/displaymodes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
)

// Thermal style declarations for 128x64 panels.

var MonoSlow128x64OverviewStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 64, Sub: "overview"},
	p:  Params{BuildFn: buildMonoSlow128x64Overview},
}

// buildMonoSlow128x64Overview builds the mono-slow-128x64-overview style with the overview layout.
func buildMonoSlow128x64Overview(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(v, ctx, d)
}

var MonoSlow128x64DetailStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 64, Sub: "detail"},
	p:  Params{BuildFn: buildMonoSlow128x64Detail},
}

// buildMonoSlow128x64Detail builds the mono-slow-128x64-detail style with the detail layout.
func buildMonoSlow128x64Detail(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(v, ctx, d)
}

var MonoSlow128x64GraphStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 64, Sub: "graph"},
	p:  Params{BuildFn: buildMonoSlow128x64Graph},
}

// buildMonoSlow128x64Graph builds the mono-slow-128x64-graph style with the graph layout.
func buildMonoSlow128x64Graph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(v, ctx, d)
}

var MonoSlow128x64MinimalStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 64, Sub: "minimal"},
	p:  Params{BuildFn: buildMonoSlow128x64Minimal},
}

// buildMonoSlow128x64Minimal builds the mono-slow-128x64-minimal style with the minimal layout.
func buildMonoSlow128x64Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var MonoFast128x64OverviewStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 64, Sub: "overview"},
	p:  Params{BuildFn: buildMonoFast128x64Overview},
}

// buildMonoFast128x64Overview builds the mono-fast-128x64-overview style with the overview layout.
func buildMonoFast128x64Overview(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(v, ctx, d)
}

var MonoFast128x64TimegraphStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 64, Sub: "timegraph"},
	p:  Params{BuildFn: buildMonoFast128x64Timegraph},
}

// buildMonoFast128x64Timegraph builds the mono-fast-128x64-timegraph style with the timegraph layout.
func buildMonoFast128x64Timegraph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildTimegraphStyle(v, ctx, d)
}

var MonoFast128x64DetailStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 64, Sub: "detail"},
	p:  Params{BuildFn: buildMonoFast128x64Detail},
}

// buildMonoFast128x64Detail builds the mono-fast-128x64-detail style with the detail layout.
func buildMonoFast128x64Detail(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(v, ctx, d)
}

var MonoFast128x64GraphStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 64, Sub: "graph"},
	p:  Params{BuildFn: buildMonoFast128x64Graph},
}

// buildMonoFast128x64Graph builds the mono-fast-128x64-graph style with the graph layout.
func buildMonoFast128x64Graph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(v, ctx, d)
}

var MonoFast128x64MinimalStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 64, Sub: "minimal"},
	p:  Params{BuildFn: buildMonoFast128x64Minimal},
}

// buildMonoFast128x64Minimal builds the mono-fast-128x64-minimal style with the minimal layout.
func buildMonoFast128x64Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var GrayscaleSlow128x64OverviewStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 64, Sub: "overview"},
	p:  Params{BuildFn: buildGrayscaleSlow128x64Overview},
}

// buildGrayscaleSlow128x64Overview builds the grayscale-slow-128x64-overview style with the overview layout.
func buildGrayscaleSlow128x64Overview(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(v, ctx, d)
}

var GrayscaleSlow128x64DetailStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 64, Sub: "detail"},
	p:  Params{BuildFn: buildGrayscaleSlow128x64Detail},
}

// buildGrayscaleSlow128x64Detail builds the grayscale-slow-128x64-detail style with the detail layout.
func buildGrayscaleSlow128x64Detail(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(v, ctx, d)
}

var GrayscaleSlow128x64GraphStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 64, Sub: "graph"},
	p:  Params{BuildFn: buildGrayscaleSlow128x64Graph},
}

// buildGrayscaleSlow128x64Graph builds the grayscale-slow-128x64-graph style with the graph layout.
func buildGrayscaleSlow128x64Graph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(v, ctx, d)
}

var GrayscaleSlow128x64MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 64, Sub: "minimal"},
	p:  Params{BuildFn: buildGrayscaleSlow128x64Minimal},
}

// buildGrayscaleSlow128x64Minimal builds the grayscale-slow-128x64-minimal style with the minimal layout.
func buildGrayscaleSlow128x64Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var GrayscaleFast128x64OverviewStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 64, Sub: "overview"},
	p:  Params{BuildFn: buildGrayscaleFast128x64Overview},
}

// buildGrayscaleFast128x64Overview builds the grayscale-fast-128x64-overview style with the overview layout.
func buildGrayscaleFast128x64Overview(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(v, ctx, d)
}

var ColorSlow128x64OverviewStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 64, Sub: "overview"},
	p:  Params{BuildFn: buildColorSlow128x64Overview},
}

// buildColorSlow128x64Overview builds the color-slow-128x64-overview style with the overview layout.
func buildColorSlow128x64Overview(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(v, ctx, d)
}

var ColorSlow128x64DetailStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 64, Sub: "detail"},
	p:  Params{BuildFn: buildColorSlow128x64Detail},
}

// buildColorSlow128x64Detail builds the color-slow-128x64-detail style with the detail layout.
func buildColorSlow128x64Detail(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(v, ctx, d)
}

var ColorSlow128x64GraphStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 64, Sub: "graph"},
	p:  Params{BuildFn: buildColorSlow128x64Graph},
}

// buildColorSlow128x64Graph builds the color-slow-128x64-graph style with the graph layout.
func buildColorSlow128x64Graph(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(v, ctx, d)
}

var ColorSlow128x64MinimalStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 64, Sub: "minimal"},
	p:  Params{BuildFn: buildColorSlow128x64Minimal},
}

// buildColorSlow128x64Minimal builds the color-slow-128x64-minimal style with the minimal layout.
func buildColorSlow128x64Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var MonoSlow128x64CompactStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 64, Sub: "compact"},
	p:  Params{BuildFn: buildMonoSlow128x64Compact},
}

// buildMonoSlow128x64Compact builds the mono-slow-128x64-compact style with the compact layout.
func buildMonoSlow128x64Compact(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(v, ctx, d)
}

var MonoFast128x64CompactStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 64, Sub: "compact"},
	p:  Params{BuildFn: buildMonoFast128x64Compact},
}

// buildMonoFast128x64Compact builds the mono-fast-128x64-compact style with the compact layout.
func buildMonoFast128x64Compact(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(v, ctx, d)
}

var GrayscaleSlow128x64CompactStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 64, Sub: "compact"},
	p:  Params{BuildFn: buildGrayscaleSlow128x64Compact},
}

// buildGrayscaleSlow128x64Compact builds the grayscale-slow-128x64-compact style with the compact layout.
func buildGrayscaleSlow128x64Compact(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(v, ctx, d)
}

var GrayscaleFast128x64CompactStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 64, Sub: "compact"},
	p:  Params{BuildFn: buildGrayscaleFast128x64Compact},
}

// buildGrayscaleFast128x64Compact builds the grayscale-fast-128x64-compact style with the compact layout.
func buildGrayscaleFast128x64Compact(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(v, ctx, d)
}

var ColorSlow128x64CompactStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 64, Sub: "compact"},
	p:  Params{BuildFn: buildColorSlow128x64Compact},
}

// buildColorSlow128x64Compact builds the color-slow-128x64-compact style with the compact layout.
func buildColorSlow128x64Compact(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(v, ctx, d)
}

var MonoSlow128x64FansStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 64, Sub: "fans"},
	p:  Params{BuildFn: buildMonoSlow128x64Fans},
}

// buildMonoSlow128x64Fans builds the mono-slow-128x64-fans style with the fans layout.
func buildMonoSlow128x64Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var MonoFast128x64FansStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 64, Sub: "fans"},
	p:  Params{BuildFn: buildMonoFast128x64Fans},
}

// buildMonoFast128x64Fans builds the mono-fast-128x64-fans style with the fans layout.
func buildMonoFast128x64Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var GrayscaleSlow128x64FansStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 64, Sub: "fans"},
	p:  Params{BuildFn: buildGrayscaleSlow128x64Fans},
}

// buildGrayscaleSlow128x64Fans builds the grayscale-slow-128x64-fans style with the fans layout.
func buildGrayscaleSlow128x64Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var GrayscaleFast128x64FansStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 64, Sub: "fans"},
	p:  Params{BuildFn: buildGrayscaleFast128x64Fans},
}

// buildGrayscaleFast128x64Fans builds the grayscale-fast-128x64-fans style with the fans layout.
func buildGrayscaleFast128x64Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var ColorSlow128x64FansStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 64, Sub: "fans"},
	p:  Params{BuildFn: buildColorSlow128x64Fans},
}

// buildColorSlow128x64Fans builds the color-slow-128x64-fans style with the fans layout.
func buildColorSlow128x64Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}
