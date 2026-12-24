package styles

import (
	"github.com/databeast/cyberhud/displaymodes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
)

// Thermal style declarations for 64x128 panels.

var MonoSlow64x128ThermometerStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 64, H: 128, Sub: "thermometer"},
	p:  Params{BuildFn: buildMonoSlow64x128Thermometer},
}

// buildMonoSlow64x128Thermometer builds the mono-slow-64x128-thermometer style with the portraitthermometer layout.
func buildMonoSlow64x128Thermometer(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(v, ctx, d)
}

var MonoSlow64x128SparkStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 64, H: 128, Sub: "spark"},
	p:  Params{BuildFn: buildMonoSlow64x128Spark},
}

// buildMonoSlow64x128Spark builds the mono-slow-64x128-spark style with the portraitspark layout.
func buildMonoSlow64x128Spark(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(v, ctx, d)
}

var MonoSlow64x128HeatmapStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 64, H: 128, Sub: "heatmap"},
	p:  Params{BuildFn: buildMonoSlow64x128Heatmap},
}

// buildMonoSlow64x128Heatmap builds the mono-slow-64x128-heatmap style with the portraitheatmap layout.
func buildMonoSlow64x128Heatmap(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(v, ctx, d)
}

var MonoSlow64x128LEDsStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 64, H: 128, Sub: "leds"},
	p:  Params{BuildFn: buildMonoSlow64x128Leds},
}

// buildMonoSlow64x128Leds builds the mono-slow-64x128-leds style with the portraitleds layout.
func buildMonoSlow64x128Leds(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(v, ctx, d)
}

var MonoSlow64x128AvgThermoStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 64, H: 128, Sub: "avg-thermo"},
	p:  Params{BuildFn: buildMonoSlow64x128AvgThermo},
}

// buildMonoSlow64x128AvgThermo builds the mono-slow-64x128-avg-thermo style with the portraitavgthermo layout.
func buildMonoSlow64x128AvgThermo(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(v, ctx, d)
}

var MonoSlow64x128MinimalStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 64, H: 128, Sub: "minimal"},
	p:  Params{BuildFn: buildMonoSlow64x128Minimal},
}

// buildMonoSlow64x128Minimal builds the mono-slow-64x128-minimal style with the minimal layout.
func buildMonoSlow64x128Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var MonoFast64x128ThermometerStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 64, H: 128, Sub: "thermometer"},
	p:  Params{BuildFn: buildMonoFast64x128Thermometer},
}

// buildMonoFast64x128Thermometer builds the mono-fast-64x128-thermometer style with the portraitthermometer layout.
func buildMonoFast64x128Thermometer(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(v, ctx, d)
}

var MonoFast64x128SparkStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 64, H: 128, Sub: "spark"},
	p:  Params{BuildFn: buildMonoFast64x128Spark},
}

// buildMonoFast64x128Spark builds the mono-fast-64x128-spark style with the portraitspark layout.
func buildMonoFast64x128Spark(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(v, ctx, d)
}

var MonoFast64x128HeatmapStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 64, H: 128, Sub: "heatmap"},
	p:  Params{BuildFn: buildMonoFast64x128Heatmap},
}

// buildMonoFast64x128Heatmap builds the mono-fast-64x128-heatmap style with the portraitheatmap layout.
func buildMonoFast64x128Heatmap(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(v, ctx, d)
}

var MonoFast64x128LEDsStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 64, H: 128, Sub: "leds"},
	p:  Params{BuildFn: buildMonoFast64x128Leds},
}

// buildMonoFast64x128Leds builds the mono-fast-64x128-leds style with the portraitleds layout.
func buildMonoFast64x128Leds(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(v, ctx, d)
}

var MonoFast64x128AvgThermoStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 64, H: 128, Sub: "avg-thermo"},
	p:  Params{BuildFn: buildMonoFast64x128AvgThermo},
}

// buildMonoFast64x128AvgThermo builds the mono-fast-64x128-avg-thermo style with the portraitavgthermo layout.
func buildMonoFast64x128AvgThermo(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(v, ctx, d)
}

var MonoFast64x128MinimalStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 64, H: 128, Sub: "minimal"},
	p:  Params{BuildFn: buildMonoFast64x128Minimal},
}

// buildMonoFast64x128Minimal builds the mono-fast-64x128-minimal style with the minimal layout.
func buildMonoFast64x128Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var GrayscaleSlow64x128ThermometerStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 64, H: 128, Sub: "thermometer"},
	p:  Params{BuildFn: buildGrayscaleSlow64x128Thermometer},
}

// buildGrayscaleSlow64x128Thermometer builds the grayscale-slow-64x128-thermometer style with the portraitthermometer layout.
func buildGrayscaleSlow64x128Thermometer(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(v, ctx, d)
}

var GrayscaleSlow64x128SparkStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 64, H: 128, Sub: "spark"},
	p:  Params{BuildFn: buildGrayscaleSlow64x128Spark},
}

// buildGrayscaleSlow64x128Spark builds the grayscale-slow-64x128-spark style with the portraitspark layout.
func buildGrayscaleSlow64x128Spark(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(v, ctx, d)
}

var GrayscaleSlow64x128HeatmapStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 64, H: 128, Sub: "heatmap"},
	p:  Params{BuildFn: buildGrayscaleSlow64x128Heatmap},
}

// buildGrayscaleSlow64x128Heatmap builds the grayscale-slow-64x128-heatmap style with the portraitheatmap layout.
func buildGrayscaleSlow64x128Heatmap(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(v, ctx, d)
}

var GrayscaleSlow64x128LEDsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 64, H: 128, Sub: "leds"},
	p:  Params{BuildFn: buildGrayscaleSlow64x128Leds},
}

// buildGrayscaleSlow64x128Leds builds the grayscale-slow-64x128-leds style with the portraitleds layout.
func buildGrayscaleSlow64x128Leds(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(v, ctx, d)
}

var GrayscaleSlow64x128AvgThermoStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 64, H: 128, Sub: "avg-thermo"},
	p:  Params{BuildFn: buildGrayscaleSlow64x128AvgThermo},
}

// buildGrayscaleSlow64x128AvgThermo builds the grayscale-slow-64x128-avg-thermo style with the portraitavgthermo layout.
func buildGrayscaleSlow64x128AvgThermo(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(v, ctx, d)
}

var GrayscaleSlow64x128MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 64, H: 128, Sub: "minimal"},
	p:  Params{BuildFn: buildGrayscaleSlow64x128Minimal},
}

// buildGrayscaleSlow64x128Minimal builds the grayscale-slow-64x128-minimal style with the minimal layout.
func buildGrayscaleSlow64x128Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var ColorSlow64x128ThermometerStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 64, H: 128, Sub: "thermometer"},
	p:  Params{BuildFn: buildColorSlow64x128Thermometer},
}

// buildColorSlow64x128Thermometer builds the color-slow-64x128-thermometer style with the portraitthermometer layout.
func buildColorSlow64x128Thermometer(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(v, ctx, d)
}

var ColorSlow64x128SparkStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 64, H: 128, Sub: "spark"},
	p:  Params{BuildFn: buildColorSlow64x128Spark},
}

// buildColorSlow64x128Spark builds the color-slow-64x128-spark style with the portraitspark layout.
func buildColorSlow64x128Spark(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(v, ctx, d)
}

var ColorSlow64x128HeatmapStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 64, H: 128, Sub: "heatmap"},
	p:  Params{BuildFn: buildColorSlow64x128Heatmap},
}

// buildColorSlow64x128Heatmap builds the color-slow-64x128-heatmap style with the portraitheatmap layout.
func buildColorSlow64x128Heatmap(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(v, ctx, d)
}

var ColorSlow64x128LEDsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 64, H: 128, Sub: "leds"},
	p:  Params{BuildFn: buildColorSlow64x128Leds},
}

// buildColorSlow64x128Leds builds the color-slow-64x128-leds style with the portraitleds layout.
func buildColorSlow64x128Leds(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(v, ctx, d)
}

var ColorSlow64x128AvgThermoStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 64, H: 128, Sub: "avg-thermo"},
	p:  Params{BuildFn: buildColorSlow64x128AvgThermo},
}

// buildColorSlow64x128AvgThermo builds the color-slow-64x128-avg-thermo style with the portraitavgthermo layout.
func buildColorSlow64x128AvgThermo(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(v, ctx, d)
}

var ColorSlow64x128MinimalStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 64, H: 128, Sub: "minimal"},
	p:  Params{BuildFn: buildColorSlow64x128Minimal},
}

// buildColorSlow64x128Minimal builds the color-slow-64x128-minimal style with the minimal layout.
func buildColorSlow64x128Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var MonoSlow64x128FansStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 64, H: 128, Sub: "fans"},
	p:  Params{BuildFn: buildMonoSlow64x128Fans},
}

// buildMonoSlow64x128Fans builds the mono-slow-64x128-fans style with the fans layout.
func buildMonoSlow64x128Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var MonoFast64x128FansStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 64, H: 128, Sub: "fans"},
	p:  Params{BuildFn: buildMonoFast64x128Fans},
}

// buildMonoFast64x128Fans builds the mono-fast-64x128-fans style with the fans layout.
func buildMonoFast64x128Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var GrayscaleSlow64x128FansStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 64, H: 128, Sub: "fans"},
	p:  Params{BuildFn: buildGrayscaleSlow64x128Fans},
}

// buildGrayscaleSlow64x128Fans builds the grayscale-slow-64x128-fans style with the fans layout.
func buildGrayscaleSlow64x128Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var ColorSlow64x128FansStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 64, H: 128, Sub: "fans"},
	p:  Params{BuildFn: buildColorSlow64x128Fans},
}

// buildColorSlow64x128Fans builds the color-slow-64x128-fans style with the fans layout.
func buildColorSlow64x128Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}
