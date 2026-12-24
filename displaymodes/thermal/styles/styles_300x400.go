package styles

import (
	"github.com/databeast/cyberhud/displaymodes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
)

// Thermal style declarations for 300x400 panels.

var GrayscaleSlow300x400ThermometerStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 300, H: 400, Sub: "thermometer"},
	p:  Params{BuildFn: buildGrayscaleSlow300x400Thermometer},
}

// buildGrayscaleSlow300x400Thermometer builds the grayscale-slow-300x400-thermometer style with the portraitthermometer layout.
func buildGrayscaleSlow300x400Thermometer(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(v, ctx, d)
}

var GrayscaleSlow300x400SparkStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 300, H: 400, Sub: "spark"},
	p:  Params{BuildFn: buildGrayscaleSlow300x400Spark},
}

// buildGrayscaleSlow300x400Spark builds the grayscale-slow-300x400-spark style with the portraitspark layout.
func buildGrayscaleSlow300x400Spark(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(v, ctx, d)
}

var GrayscaleSlow300x400HeatmapStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 300, H: 400, Sub: "heatmap"},
	p:  Params{BuildFn: buildGrayscaleSlow300x400Heatmap},
}

// buildGrayscaleSlow300x400Heatmap builds the grayscale-slow-300x400-heatmap style with the portraitheatmap layout.
func buildGrayscaleSlow300x400Heatmap(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(v, ctx, d)
}

var GrayscaleSlow300x400LEDsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 300, H: 400, Sub: "leds"},
	p:  Params{BuildFn: buildGrayscaleSlow300x400Leds},
}

// buildGrayscaleSlow300x400Leds builds the grayscale-slow-300x400-leds style with the portraitleds layout.
func buildGrayscaleSlow300x400Leds(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(v, ctx, d)
}

var GrayscaleSlow300x400AvgThermoStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 300, H: 400, Sub: "avg-thermo"},
	p:  Params{BuildFn: buildGrayscaleSlow300x400AvgThermo},
}

// buildGrayscaleSlow300x400AvgThermo builds the grayscale-slow-300x400-avg-thermo style with the portraitavgthermo layout.
func buildGrayscaleSlow300x400AvgThermo(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(v, ctx, d)
}

var GrayscaleSlow300x400MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 300, H: 400, Sub: "minimal"},
	p:  Params{BuildFn: buildGrayscaleSlow300x400Minimal},
}

// buildGrayscaleSlow300x400Minimal builds the grayscale-slow-300x400-minimal style with the minimal layout.
func buildGrayscaleSlow300x400Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var ColorSlow300x400ThermometerStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 300, H: 400, Sub: "thermometer"},
	p:  Params{BuildFn: buildColorSlow300x400Thermometer},
}

// buildColorSlow300x400Thermometer builds the color-slow-300x400-thermometer style with the portraitthermometer layout.
func buildColorSlow300x400Thermometer(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(v, ctx, d)
}

var ColorSlow300x400SparkStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 300, H: 400, Sub: "spark"},
	p:  Params{BuildFn: buildColorSlow300x400Spark},
}

// buildColorSlow300x400Spark builds the color-slow-300x400-spark style with the portraitspark layout.
func buildColorSlow300x400Spark(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(v, ctx, d)
}

var ColorSlow300x400HeatmapStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 300, H: 400, Sub: "heatmap"},
	p:  Params{BuildFn: buildColorSlow300x400Heatmap},
}

// buildColorSlow300x400Heatmap builds the color-slow-300x400-heatmap style with the portraitheatmap layout.
func buildColorSlow300x400Heatmap(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(v, ctx, d)
}

var ColorSlow300x400LEDsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 300, H: 400, Sub: "leds"},
	p:  Params{BuildFn: buildColorSlow300x400Leds},
}

// buildColorSlow300x400Leds builds the color-slow-300x400-leds style with the portraitleds layout.
func buildColorSlow300x400Leds(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(v, ctx, d)
}

var ColorSlow300x400AvgThermoStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 300, H: 400, Sub: "avg-thermo"},
	p:  Params{BuildFn: buildColorSlow300x400AvgThermo},
}

// buildColorSlow300x400AvgThermo builds the color-slow-300x400-avg-thermo style with the portraitavgthermo layout.
func buildColorSlow300x400AvgThermo(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(v, ctx, d)
}

var ColorSlow300x400MinimalStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 300, H: 400, Sub: "minimal"},
	p:  Params{BuildFn: buildColorSlow300x400Minimal},
}

// buildColorSlow300x400Minimal builds the color-slow-300x400-minimal style with the minimal layout.
func buildColorSlow300x400Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var GrayscaleSlow300x400FansStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 300, H: 400, Sub: "fans"},
	p:  Params{BuildFn: buildGrayscaleSlow300x400Fans},
}

// buildGrayscaleSlow300x400Fans builds the grayscale-slow-300x400-fans style with the fans layout.
func buildGrayscaleSlow300x400Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var ColorSlow300x400FansStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 300, H: 400, Sub: "fans"},
	p:  Params{BuildFn: buildColorSlow300x400Fans},
}

// buildColorSlow300x400Fans builds the color-slow-300x400-fans style with the fans layout.
func buildColorSlow300x400Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}
