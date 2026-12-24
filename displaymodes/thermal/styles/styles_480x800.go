package styles

import (
	"github.com/databeast/cyberhud/displaymodes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
)

// Thermal style declarations for 480x800 panels.

var GrayscaleSlow480x800ThermometerStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 480, H: 800, Sub: "thermometer"},
	p:  Params{BuildFn: buildGrayscaleSlow480x800Thermometer},
}

// buildGrayscaleSlow480x800Thermometer builds the grayscale-slow-480x800-thermometer style with the portraitthermometer layout.
func buildGrayscaleSlow480x800Thermometer(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(v, ctx, d)
}

var GrayscaleSlow480x800SparkStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 480, H: 800, Sub: "spark"},
	p:  Params{BuildFn: buildGrayscaleSlow480x800Spark},
}

// buildGrayscaleSlow480x800Spark builds the grayscale-slow-480x800-spark style with the portraitspark layout.
func buildGrayscaleSlow480x800Spark(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(v, ctx, d)
}

var GrayscaleSlow480x800HeatmapStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 480, H: 800, Sub: "heatmap"},
	p:  Params{BuildFn: buildGrayscaleSlow480x800Heatmap},
}

// buildGrayscaleSlow480x800Heatmap builds the grayscale-slow-480x800-heatmap style with the portraitheatmap layout.
func buildGrayscaleSlow480x800Heatmap(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(v, ctx, d)
}

var GrayscaleSlow480x800LEDsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 480, H: 800, Sub: "leds"},
	p:  Params{BuildFn: buildGrayscaleSlow480x800Leds},
}

// buildGrayscaleSlow480x800Leds builds the grayscale-slow-480x800-leds style with the portraitleds layout.
func buildGrayscaleSlow480x800Leds(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(v, ctx, d)
}

var GrayscaleSlow480x800AvgThermoStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 480, H: 800, Sub: "avg-thermo"},
	p:  Params{BuildFn: buildGrayscaleSlow480x800AvgThermo},
}

// buildGrayscaleSlow480x800AvgThermo builds the grayscale-slow-480x800-avg-thermo style with the portraitavgthermo layout.
func buildGrayscaleSlow480x800AvgThermo(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(v, ctx, d)
}

var GrayscaleSlow480x800MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 480, H: 800, Sub: "minimal"},
	p:  Params{BuildFn: buildGrayscaleSlow480x800Minimal},
}

// buildGrayscaleSlow480x800Minimal builds the grayscale-slow-480x800-minimal style with the minimal layout.
func buildGrayscaleSlow480x800Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var GrayscaleFast480x800ThermometerStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 800, Sub: "thermometer"},
	p:  Params{BuildFn: buildGrayscaleFast480x800Thermometer},
}

// buildGrayscaleFast480x800Thermometer builds the grayscale-fast-480x800-thermometer style with the portraitthermometer layout.
func buildGrayscaleFast480x800Thermometer(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(v, ctx, d)
}

var GrayscaleFast480x800SparkStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 800, Sub: "spark"},
	p:  Params{BuildFn: buildGrayscaleFast480x800Spark},
}

// buildGrayscaleFast480x800Spark builds the grayscale-fast-480x800-spark style with the portraitspark layout.
func buildGrayscaleFast480x800Spark(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(v, ctx, d)
}

var GrayscaleFast480x800HeatmapStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 800, Sub: "heatmap"},
	p:  Params{BuildFn: buildGrayscaleFast480x800Heatmap},
}

// buildGrayscaleFast480x800Heatmap builds the grayscale-fast-480x800-heatmap style with the portraitheatmap layout.
func buildGrayscaleFast480x800Heatmap(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(v, ctx, d)
}

var GrayscaleFast480x800LEDsStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 800, Sub: "leds"},
	p:  Params{BuildFn: buildGrayscaleFast480x800Leds},
}

// buildGrayscaleFast480x800Leds builds the grayscale-fast-480x800-leds style with the portraitleds layout.
func buildGrayscaleFast480x800Leds(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(v, ctx, d)
}

var GrayscaleFast480x800AvgThermoStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 800, Sub: "avg-thermo"},
	p:  Params{BuildFn: buildGrayscaleFast480x800AvgThermo},
}

// buildGrayscaleFast480x800AvgThermo builds the grayscale-fast-480x800-avg-thermo style with the portraitavgthermo layout.
func buildGrayscaleFast480x800AvgThermo(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(v, ctx, d)
}

var GrayscaleFast480x800MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 800, Sub: "minimal"},
	p:  Params{BuildFn: buildGrayscaleFast480x800Minimal},
}

// buildGrayscaleFast480x800Minimal builds the grayscale-fast-480x800-minimal style with the minimal layout.
func buildGrayscaleFast480x800Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var ColorSlow480x800ThermometerStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 480, H: 800, Sub: "thermometer"},
	p:  Params{BuildFn: buildColorSlow480x800Thermometer},
}

// buildColorSlow480x800Thermometer builds the color-slow-480x800-thermometer style with the portraitthermometer layout.
func buildColorSlow480x800Thermometer(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(v, ctx, d)
}

var ColorSlow480x800SparkStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 480, H: 800, Sub: "spark"},
	p:  Params{BuildFn: buildColorSlow480x800Spark},
}

// buildColorSlow480x800Spark builds the color-slow-480x800-spark style with the portraitspark layout.
func buildColorSlow480x800Spark(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(v, ctx, d)
}

var ColorSlow480x800HeatmapStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 480, H: 800, Sub: "heatmap"},
	p:  Params{BuildFn: buildColorSlow480x800Heatmap},
}

// buildColorSlow480x800Heatmap builds the color-slow-480x800-heatmap style with the portraitheatmap layout.
func buildColorSlow480x800Heatmap(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(v, ctx, d)
}

var ColorSlow480x800LEDsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 480, H: 800, Sub: "leds"},
	p:  Params{BuildFn: buildColorSlow480x800Leds},
}

// buildColorSlow480x800Leds builds the color-slow-480x800-leds style with the portraitleds layout.
func buildColorSlow480x800Leds(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(v, ctx, d)
}

var ColorSlow480x800AvgThermoStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 480, H: 800, Sub: "avg-thermo"},
	p:  Params{BuildFn: buildColorSlow480x800AvgThermo},
}

// buildColorSlow480x800AvgThermo builds the color-slow-480x800-avg-thermo style with the portraitavgthermo layout.
func buildColorSlow480x800AvgThermo(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(v, ctx, d)
}

var ColorSlow480x800MinimalStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 480, H: 800, Sub: "minimal"},
	p:  Params{BuildFn: buildColorSlow480x800Minimal},
}

// buildColorSlow480x800Minimal builds the color-slow-480x800-minimal style with the minimal layout.
func buildColorSlow480x800Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var ColorFast480x800ThermometerStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 480, H: 800, Sub: "thermometer"},
	p:  Params{BuildFn: buildColorFast480x800Thermometer},
}

// buildColorFast480x800Thermometer builds the color-fast-480x800-thermometer style with the portraitthermometer layout.
func buildColorFast480x800Thermometer(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(v, ctx, d)
}

var ColorFast480x800SparkStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 480, H: 800, Sub: "spark"},
	p:  Params{BuildFn: buildColorFast480x800Spark},
}

// buildColorFast480x800Spark builds the color-fast-480x800-spark style with the portraitspark layout.
func buildColorFast480x800Spark(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(v, ctx, d)
}

var ColorFast480x800HeatmapStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 480, H: 800, Sub: "heatmap"},
	p:  Params{BuildFn: buildColorFast480x800Heatmap},
}

// buildColorFast480x800Heatmap builds the color-fast-480x800-heatmap style with the portraitheatmap layout.
func buildColorFast480x800Heatmap(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(v, ctx, d)
}

var ColorFast480x800LEDsStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 480, H: 800, Sub: "leds"},
	p:  Params{BuildFn: buildColorFast480x800Leds},
}

// buildColorFast480x800Leds builds the color-fast-480x800-leds style with the portraitleds layout.
func buildColorFast480x800Leds(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(v, ctx, d)
}

var ColorFast480x800AvgThermoStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 480, H: 800, Sub: "avg-thermo"},
	p:  Params{BuildFn: buildColorFast480x800AvgThermo},
}

// buildColorFast480x800AvgThermo builds the color-fast-480x800-avg-thermo style with the portraitavgthermo layout.
func buildColorFast480x800AvgThermo(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(v, ctx, d)
}

var ColorFast480x800MinimalStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 480, H: 800, Sub: "minimal"},
	p:  Params{BuildFn: buildColorFast480x800Minimal},
}

// buildColorFast480x800Minimal builds the color-fast-480x800-minimal style with the minimal layout.
func buildColorFast480x800Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var GrayscaleSlow480x800FansStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 480, H: 800, Sub: "fans"},
	p:  Params{BuildFn: buildGrayscaleSlow480x800Fans},
}

// buildGrayscaleSlow480x800Fans builds the grayscale-slow-480x800-fans style with the fans layout.
func buildGrayscaleSlow480x800Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var GrayscaleFast480x800FansStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 800, Sub: "fans"},
	p:  Params{BuildFn: buildGrayscaleFast480x800Fans},
}

// buildGrayscaleFast480x800Fans builds the grayscale-fast-480x800-fans style with the fans layout.
func buildGrayscaleFast480x800Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var ColorSlow480x800FansStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 480, H: 800, Sub: "fans"},
	p:  Params{BuildFn: buildColorSlow480x800Fans},
}

// buildColorSlow480x800Fans builds the color-slow-480x800-fans style with the fans layout.
func buildColorSlow480x800Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var ColorFast480x800FansStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 480, H: 800, Sub: "fans"},
	p:  Params{BuildFn: buildColorFast480x800Fans},
}

// buildColorFast480x800Fans builds the color-fast-480x800-fans style with the fans layout.
func buildColorFast480x800Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}
