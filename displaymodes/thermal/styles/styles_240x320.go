package styles

import (
	"github.com/databeast/cyberhud/displaymodes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
)

// Thermal style declarations for 240x320 panels.

var MonoSlow240x320ThermometerStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 320, Sub: "thermometer"},
	p:  Params{BuildFn: buildMonoSlow240x320Thermometer},
}

// buildMonoSlow240x320Thermometer builds the mono-slow-240x320-thermometer style with the portraitthermometer layout.
func buildMonoSlow240x320Thermometer(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(v, ctx, d)
}

var MonoSlow240x320SparkStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 320, Sub: "spark"},
	p:  Params{BuildFn: buildMonoSlow240x320Spark},
}

// buildMonoSlow240x320Spark builds the mono-slow-240x320-spark style with the portraitspark layout.
func buildMonoSlow240x320Spark(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(v, ctx, d)
}

var MonoSlow240x320HeatmapStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 320, Sub: "heatmap"},
	p:  Params{BuildFn: buildMonoSlow240x320Heatmap},
}

// buildMonoSlow240x320Heatmap builds the mono-slow-240x320-heatmap style with the portraitheatmap layout.
func buildMonoSlow240x320Heatmap(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(v, ctx, d)
}

var MonoSlow240x320LEDsStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 320, Sub: "leds"},
	p:  Params{BuildFn: buildMonoSlow240x320Leds},
}

// buildMonoSlow240x320Leds builds the mono-slow-240x320-leds style with the portraitleds layout.
func buildMonoSlow240x320Leds(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(v, ctx, d)
}

var MonoSlow240x320AvgThermoStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 320, Sub: "avg-thermo"},
	p:  Params{BuildFn: buildMonoSlow240x320AvgThermo},
}

// buildMonoSlow240x320AvgThermo builds the mono-slow-240x320-avg-thermo style with the portraitavgthermo layout.
func buildMonoSlow240x320AvgThermo(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(v, ctx, d)
}

var MonoSlow240x320MinimalStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 320, Sub: "minimal"},
	p:  Params{BuildFn: buildMonoSlow240x320Minimal},
}

// buildMonoSlow240x320Minimal builds the mono-slow-240x320-minimal style with the minimal layout.
func buildMonoSlow240x320Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var GrayscaleSlow240x320ThermometerStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 320, Sub: "thermometer"},
	p:  Params{BuildFn: buildGrayscaleSlow240x320Thermometer},
}

// buildGrayscaleSlow240x320Thermometer builds the grayscale-slow-240x320-thermometer style with the portraitthermometer layout.
func buildGrayscaleSlow240x320Thermometer(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(v, ctx, d)
}

var GrayscaleSlow240x320SparkStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 320, Sub: "spark"},
	p:  Params{BuildFn: buildGrayscaleSlow240x320Spark},
}

// buildGrayscaleSlow240x320Spark builds the grayscale-slow-240x320-spark style with the portraitspark layout.
func buildGrayscaleSlow240x320Spark(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(v, ctx, d)
}

var GrayscaleSlow240x320HeatmapStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 320, Sub: "heatmap"},
	p:  Params{BuildFn: buildGrayscaleSlow240x320Heatmap},
}

// buildGrayscaleSlow240x320Heatmap builds the grayscale-slow-240x320-heatmap style with the portraitheatmap layout.
func buildGrayscaleSlow240x320Heatmap(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(v, ctx, d)
}

var GrayscaleSlow240x320LEDsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 320, Sub: "leds"},
	p:  Params{BuildFn: buildGrayscaleSlow240x320Leds},
}

// buildGrayscaleSlow240x320Leds builds the grayscale-slow-240x320-leds style with the portraitleds layout.
func buildGrayscaleSlow240x320Leds(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(v, ctx, d)
}

var GrayscaleSlow240x320AvgThermoStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 320, Sub: "avg-thermo"},
	p:  Params{BuildFn: buildGrayscaleSlow240x320AvgThermo},
}

// buildGrayscaleSlow240x320AvgThermo builds the grayscale-slow-240x320-avg-thermo style with the portraitavgthermo layout.
func buildGrayscaleSlow240x320AvgThermo(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(v, ctx, d)
}

var GrayscaleSlow240x320MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 320, Sub: "minimal"},
	p:  Params{BuildFn: buildGrayscaleSlow240x320Minimal},
}

// buildGrayscaleSlow240x320Minimal builds the grayscale-slow-240x320-minimal style with the minimal layout.
func buildGrayscaleSlow240x320Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var GrayscaleFast240x320ThermometerStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 320, Sub: "thermometer"},
	p:  Params{BuildFn: buildGrayscaleFast240x320Thermometer},
}

// buildGrayscaleFast240x320Thermometer builds the grayscale-fast-240x320-thermometer style with the portraitthermometer layout.
func buildGrayscaleFast240x320Thermometer(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(v, ctx, d)
}

var GrayscaleFast240x320SparkStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 320, Sub: "spark"},
	p:  Params{BuildFn: buildGrayscaleFast240x320Spark},
}

// buildGrayscaleFast240x320Spark builds the grayscale-fast-240x320-spark style with the portraitspark layout.
func buildGrayscaleFast240x320Spark(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(v, ctx, d)
}

var GrayscaleFast240x320HeatmapStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 320, Sub: "heatmap"},
	p:  Params{BuildFn: buildGrayscaleFast240x320Heatmap},
}

// buildGrayscaleFast240x320Heatmap builds the grayscale-fast-240x320-heatmap style with the portraitheatmap layout.
func buildGrayscaleFast240x320Heatmap(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(v, ctx, d)
}

var GrayscaleFast240x320LEDsStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 320, Sub: "leds"},
	p:  Params{BuildFn: buildGrayscaleFast240x320Leds},
}

// buildGrayscaleFast240x320Leds builds the grayscale-fast-240x320-leds style with the portraitleds layout.
func buildGrayscaleFast240x320Leds(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(v, ctx, d)
}

var GrayscaleFast240x320AvgThermoStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 320, Sub: "avg-thermo"},
	p:  Params{BuildFn: buildGrayscaleFast240x320AvgThermo},
}

// buildGrayscaleFast240x320AvgThermo builds the grayscale-fast-240x320-avg-thermo style with the portraitavgthermo layout.
func buildGrayscaleFast240x320AvgThermo(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(v, ctx, d)
}

var GrayscaleFast240x320MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 320, Sub: "minimal"},
	p:  Params{BuildFn: buildGrayscaleFast240x320Minimal},
}

// buildGrayscaleFast240x320Minimal builds the grayscale-fast-240x320-minimal style with the minimal layout.
func buildGrayscaleFast240x320Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var ColorSlow240x320ThermometerStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 320, Sub: "thermometer"},
	p:  Params{BuildFn: buildColorSlow240x320Thermometer},
}

// buildColorSlow240x320Thermometer builds the color-slow-240x320-thermometer style with the portraitthermometer layout.
func buildColorSlow240x320Thermometer(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(v, ctx, d)
}

var ColorSlow240x320SparkStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 320, Sub: "spark"},
	p:  Params{BuildFn: buildColorSlow240x320Spark},
}

// buildColorSlow240x320Spark builds the color-slow-240x320-spark style with the portraitspark layout.
func buildColorSlow240x320Spark(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(v, ctx, d)
}

var ColorSlow240x320HeatmapStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 320, Sub: "heatmap"},
	p:  Params{BuildFn: buildColorSlow240x320Heatmap},
}

// buildColorSlow240x320Heatmap builds the color-slow-240x320-heatmap style with the portraitheatmap layout.
func buildColorSlow240x320Heatmap(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(v, ctx, d)
}

var ColorSlow240x320LEDsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 320, Sub: "leds"},
	p:  Params{BuildFn: buildColorSlow240x320Leds},
}

// buildColorSlow240x320Leds builds the color-slow-240x320-leds style with the portraitleds layout.
func buildColorSlow240x320Leds(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(v, ctx, d)
}

var ColorSlow240x320AvgThermoStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 320, Sub: "avg-thermo"},
	p:  Params{BuildFn: buildColorSlow240x320AvgThermo},
}

// buildColorSlow240x320AvgThermo builds the color-slow-240x320-avg-thermo style with the portraitavgthermo layout.
func buildColorSlow240x320AvgThermo(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(v, ctx, d)
}

var ColorSlow240x320MinimalStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 320, Sub: "minimal"},
	p:  Params{BuildFn: buildColorSlow240x320Minimal},
}

// buildColorSlow240x320Minimal builds the color-slow-240x320-minimal style with the minimal layout.
func buildColorSlow240x320Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var ColorFast240x320ThermometerStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 320, Sub: "thermometer"},
	p:  Params{BuildFn: buildColorFast240x320Thermometer},
}

// buildColorFast240x320Thermometer builds the color-fast-240x320-thermometer style with the portraitthermometer layout.
func buildColorFast240x320Thermometer(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(v, ctx, d)
}

var ColorFast240x320OverviewStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 320, Sub: "overview"},
	p:  Params{BuildFn: buildColorFast240x320Overview},
}

// buildColorFast240x320Overview builds the color-fast-240x320-overview style with the overview layout.
func buildColorFast240x320Overview(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(v, ctx, d)
}

var ColorFast240x320SparkStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 320, Sub: "spark"},
	p:  Params{BuildFn: buildColorFast240x320Spark},
}

// buildColorFast240x320Spark builds the color-fast-240x320-spark style with the portraitspark layout.
func buildColorFast240x320Spark(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(v, ctx, d)
}

var ColorFast240x320HeatmapStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 320, Sub: "heatmap"},
	p:  Params{BuildFn: buildColorFast240x320Heatmap},
}

// buildColorFast240x320Heatmap builds the color-fast-240x320-heatmap style with the portraitheatmap layout.
func buildColorFast240x320Heatmap(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(v, ctx, d)
}

var ColorFast240x320LEDsStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 320, Sub: "leds"},
	p:  Params{BuildFn: buildColorFast240x320Leds},
}

// buildColorFast240x320Leds builds the color-fast-240x320-leds style with the portraitleds layout.
func buildColorFast240x320Leds(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(v, ctx, d)
}

var ColorFast240x320AvgThermoStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 320, Sub: "avg-thermo"},
	p:  Params{BuildFn: buildColorFast240x320AvgThermo},
}

// buildColorFast240x320AvgThermo builds the color-fast-240x320-avg-thermo style with the portraitavgthermo layout.
func buildColorFast240x320AvgThermo(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(v, ctx, d)
}

var ColorFast240x320MinimalStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 320, Sub: "minimal"},
	p:  Params{BuildFn: buildColorFast240x320Minimal},
}

// buildColorFast240x320Minimal builds the color-fast-240x320-minimal style with the minimal layout.
func buildColorFast240x320Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var MonoSlow240x320FansStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 320, Sub: "fans"},
	p:  Params{BuildFn: buildMonoSlow240x320Fans},
}

// buildMonoSlow240x320Fans builds the mono-slow-240x320-fans style with the fans layout.
func buildMonoSlow240x320Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var GrayscaleSlow240x320FansStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 320, Sub: "fans"},
	p:  Params{BuildFn: buildGrayscaleSlow240x320Fans},
}

// buildGrayscaleSlow240x320Fans builds the grayscale-slow-240x320-fans style with the fans layout.
func buildGrayscaleSlow240x320Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var GrayscaleFast240x320FansStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 320, Sub: "fans"},
	p:  Params{BuildFn: buildGrayscaleFast240x320Fans},
}

// buildGrayscaleFast240x320Fans builds the grayscale-fast-240x320-fans style with the fans layout.
func buildGrayscaleFast240x320Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var ColorSlow240x320FansStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 320, Sub: "fans"},
	p:  Params{BuildFn: buildColorSlow240x320Fans},
}

// buildColorSlow240x320Fans builds the color-slow-240x320-fans style with the fans layout.
func buildColorSlow240x320Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var ColorFast240x320FansStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 320, Sub: "fans"},
	p:  Params{BuildFn: buildColorFast240x320Fans},
}

// buildColorFast240x320Fans builds the color-fast-240x320-fans style with the fans layout.
func buildColorFast240x320Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}
