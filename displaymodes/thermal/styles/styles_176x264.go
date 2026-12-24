package styles

import (
	"github.com/databeast/cyberhud/displaymodes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
)

// Thermal style declarations for 176x264 panels.

var GrayscaleSlow176x264ThermometerStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 176, H: 264, Sub: "thermometer"},
	p:  Params{BuildFn: buildGrayscaleSlow176x264Thermometer},
}

// buildGrayscaleSlow176x264Thermometer builds the grayscale-slow-176x264-thermometer style with the portraitthermometer layout.
func buildGrayscaleSlow176x264Thermometer(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(v, ctx, d)
}

var GrayscaleSlow176x264SparkStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 176, H: 264, Sub: "spark"},
	p:  Params{BuildFn: buildGrayscaleSlow176x264Spark},
}

// buildGrayscaleSlow176x264Spark builds the grayscale-slow-176x264-spark style with the portraitspark layout.
func buildGrayscaleSlow176x264Spark(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(v, ctx, d)
}

var GrayscaleSlow176x264HeatmapStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 176, H: 264, Sub: "heatmap"},
	p:  Params{BuildFn: buildGrayscaleSlow176x264Heatmap},
}

// buildGrayscaleSlow176x264Heatmap builds the grayscale-slow-176x264-heatmap style with the portraitheatmap layout.
func buildGrayscaleSlow176x264Heatmap(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(v, ctx, d)
}

var GrayscaleSlow176x264LEDsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 176, H: 264, Sub: "leds"},
	p:  Params{BuildFn: buildGrayscaleSlow176x264Leds},
}

// buildGrayscaleSlow176x264Leds builds the grayscale-slow-176x264-leds style with the portraitleds layout.
func buildGrayscaleSlow176x264Leds(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(v, ctx, d)
}

var GrayscaleSlow176x264AvgThermoStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 176, H: 264, Sub: "avg-thermo"},
	p:  Params{BuildFn: buildGrayscaleSlow176x264AvgThermo},
}

// buildGrayscaleSlow176x264AvgThermo builds the grayscale-slow-176x264-avg-thermo style with the portraitavgthermo layout.
func buildGrayscaleSlow176x264AvgThermo(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(v, ctx, d)
}

var GrayscaleSlow176x264MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 176, H: 264, Sub: "minimal"},
	p:  Params{BuildFn: buildGrayscaleSlow176x264Minimal},
}

// buildGrayscaleSlow176x264Minimal builds the grayscale-slow-176x264-minimal style with the minimal layout.
func buildGrayscaleSlow176x264Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var ColorSlow176x264ThermometerStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 176, H: 264, Sub: "thermometer"},
	p:  Params{BuildFn: buildColorSlow176x264Thermometer},
}

// buildColorSlow176x264Thermometer builds the color-slow-176x264-thermometer style with the portraitthermometer layout.
func buildColorSlow176x264Thermometer(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(v, ctx, d)
}

var ColorSlow176x264SparkStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 176, H: 264, Sub: "spark"},
	p:  Params{BuildFn: buildColorSlow176x264Spark},
}

// buildColorSlow176x264Spark builds the color-slow-176x264-spark style with the portraitspark layout.
func buildColorSlow176x264Spark(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(v, ctx, d)
}

var ColorSlow176x264HeatmapStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 176, H: 264, Sub: "heatmap"},
	p:  Params{BuildFn: buildColorSlow176x264Heatmap},
}

// buildColorSlow176x264Heatmap builds the color-slow-176x264-heatmap style with the portraitheatmap layout.
func buildColorSlow176x264Heatmap(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(v, ctx, d)
}

var ColorSlow176x264LEDsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 176, H: 264, Sub: "leds"},
	p:  Params{BuildFn: buildColorSlow176x264Leds},
}

// buildColorSlow176x264Leds builds the color-slow-176x264-leds style with the portraitleds layout.
func buildColorSlow176x264Leds(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(v, ctx, d)
}

var ColorSlow176x264AvgThermoStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 176, H: 264, Sub: "avg-thermo"},
	p:  Params{BuildFn: buildColorSlow176x264AvgThermo},
}

// buildColorSlow176x264AvgThermo builds the color-slow-176x264-avg-thermo style with the portraitavgthermo layout.
func buildColorSlow176x264AvgThermo(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(v, ctx, d)
}

var ColorSlow176x264MinimalStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 176, H: 264, Sub: "minimal"},
	p:  Params{BuildFn: buildColorSlow176x264Minimal},
}

// buildColorSlow176x264Minimal builds the color-slow-176x264-minimal style with the minimal layout.
func buildColorSlow176x264Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var GrayscaleSlow176x264CompactStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 176, H: 264, Sub: "compact"},
	p:  Params{BuildFn: buildGrayscaleSlow176x264Compact},
}

// buildGrayscaleSlow176x264Compact builds the grayscale-slow-176x264-compact style with the compact layout.
func buildGrayscaleSlow176x264Compact(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(v, ctx, d)
}

var ColorSlow176x264CompactStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 176, H: 264, Sub: "compact"},
	p:  Params{BuildFn: buildColorSlow176x264Compact},
}

// buildColorSlow176x264Compact builds the color-slow-176x264-compact style with the compact layout.
func buildColorSlow176x264Compact(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(v, ctx, d)
}

var GrayscaleSlow176x264FansStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 176, H: 264, Sub: "fans"},
	p:  Params{BuildFn: buildGrayscaleSlow176x264Fans},
}

// buildGrayscaleSlow176x264Fans builds the grayscale-slow-176x264-fans style with the fans layout.
func buildGrayscaleSlow176x264Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var ColorSlow176x264FansStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 176, H: 264, Sub: "fans"},
	p:  Params{BuildFn: buildColorSlow176x264Fans},
}

// buildColorSlow176x264Fans builds the color-slow-176x264-fans style with the fans layout.
func buildColorSlow176x264Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}
