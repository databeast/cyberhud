package styles

import (
	"github.com/databeast/cyberhud/displaymodes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
)

// Thermal style declarations for 80x160 panels.

var MonoSlow80x160ThermometerStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 80, H: 160, Sub: "thermometer"},
	p:  Params{BuildFn: buildMonoSlow80x160Thermometer},
}

// buildMonoSlow80x160Thermometer builds the mono-slow-80x160-thermometer style with the portraitthermometer layout.
func buildMonoSlow80x160Thermometer(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(v, ctx, d)
}

var MonoSlow80x160SparkStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 80, H: 160, Sub: "spark"},
	p:  Params{BuildFn: buildMonoSlow80x160Spark},
}

// buildMonoSlow80x160Spark builds the mono-slow-80x160-spark style with the portraitspark layout.
func buildMonoSlow80x160Spark(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(v, ctx, d)
}

var MonoSlow80x160HeatmapStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 80, H: 160, Sub: "heatmap"},
	p:  Params{BuildFn: buildMonoSlow80x160Heatmap},
}

// buildMonoSlow80x160Heatmap builds the mono-slow-80x160-heatmap style with the portraitheatmap layout.
func buildMonoSlow80x160Heatmap(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(v, ctx, d)
}

var MonoSlow80x160LEDsStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 80, H: 160, Sub: "leds"},
	p:  Params{BuildFn: buildMonoSlow80x160Leds},
}

// buildMonoSlow80x160Leds builds the mono-slow-80x160-leds style with the portraitleds layout.
func buildMonoSlow80x160Leds(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(v, ctx, d)
}

var MonoSlow80x160AvgThermoStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 80, H: 160, Sub: "avg-thermo"},
	p:  Params{BuildFn: buildMonoSlow80x160AvgThermo},
}

// buildMonoSlow80x160AvgThermo builds the mono-slow-80x160-avg-thermo style with the portraitavgthermo layout.
func buildMonoSlow80x160AvgThermo(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(v, ctx, d)
}

var MonoSlow80x160MinimalStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 80, H: 160, Sub: "minimal"},
	p:  Params{BuildFn: buildMonoSlow80x160Minimal},
}

// buildMonoSlow80x160Minimal builds the mono-slow-80x160-minimal style with the minimal layout.
func buildMonoSlow80x160Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var GrayscaleSlow80x160ThermometerStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 80, H: 160, Sub: "thermometer"},
	p:  Params{BuildFn: buildGrayscaleSlow80x160Thermometer},
}

// buildGrayscaleSlow80x160Thermometer builds the grayscale-slow-80x160-thermometer style with the portraitthermometer layout.
func buildGrayscaleSlow80x160Thermometer(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(v, ctx, d)
}

var GrayscaleSlow80x160SparkStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 80, H: 160, Sub: "spark"},
	p:  Params{BuildFn: buildGrayscaleSlow80x160Spark},
}

// buildGrayscaleSlow80x160Spark builds the grayscale-slow-80x160-spark style with the portraitspark layout.
func buildGrayscaleSlow80x160Spark(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(v, ctx, d)
}

var GrayscaleSlow80x160HeatmapStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 80, H: 160, Sub: "heatmap"},
	p:  Params{BuildFn: buildGrayscaleSlow80x160Heatmap},
}

// buildGrayscaleSlow80x160Heatmap builds the grayscale-slow-80x160-heatmap style with the portraitheatmap layout.
func buildGrayscaleSlow80x160Heatmap(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(v, ctx, d)
}

var GrayscaleSlow80x160LEDsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 80, H: 160, Sub: "leds"},
	p:  Params{BuildFn: buildGrayscaleSlow80x160Leds},
}

// buildGrayscaleSlow80x160Leds builds the grayscale-slow-80x160-leds style with the portraitleds layout.
func buildGrayscaleSlow80x160Leds(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(v, ctx, d)
}

var GrayscaleSlow80x160AvgThermoStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 80, H: 160, Sub: "avg-thermo"},
	p:  Params{BuildFn: buildGrayscaleSlow80x160AvgThermo},
}

// buildGrayscaleSlow80x160AvgThermo builds the grayscale-slow-80x160-avg-thermo style with the portraitavgthermo layout.
func buildGrayscaleSlow80x160AvgThermo(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(v, ctx, d)
}

var GrayscaleSlow80x160MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 80, H: 160, Sub: "minimal"},
	p:  Params{BuildFn: buildGrayscaleSlow80x160Minimal},
}

// buildGrayscaleSlow80x160Minimal builds the grayscale-slow-80x160-minimal style with the minimal layout.
func buildGrayscaleSlow80x160Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var GrayscaleFast80x160ThermometerStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 80, H: 160, Sub: "thermometer"},
	p:  Params{BuildFn: buildGrayscaleFast80x160Thermometer},
}

// buildGrayscaleFast80x160Thermometer builds the grayscale-fast-80x160-thermometer style with the portraitthermometer layout.
func buildGrayscaleFast80x160Thermometer(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(v, ctx, d)
}

var GrayscaleFast80x160SparkStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 80, H: 160, Sub: "spark"},
	p:  Params{BuildFn: buildGrayscaleFast80x160Spark},
}

// buildGrayscaleFast80x160Spark builds the grayscale-fast-80x160-spark style with the portraitspark layout.
func buildGrayscaleFast80x160Spark(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(v, ctx, d)
}

var GrayscaleFast80x160HeatmapStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 80, H: 160, Sub: "heatmap"},
	p:  Params{BuildFn: buildGrayscaleFast80x160Heatmap},
}

// buildGrayscaleFast80x160Heatmap builds the grayscale-fast-80x160-heatmap style with the portraitheatmap layout.
func buildGrayscaleFast80x160Heatmap(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(v, ctx, d)
}

var GrayscaleFast80x160LEDsStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 80, H: 160, Sub: "leds"},
	p:  Params{BuildFn: buildGrayscaleFast80x160Leds},
}

// buildGrayscaleFast80x160Leds builds the grayscale-fast-80x160-leds style with the portraitleds layout.
func buildGrayscaleFast80x160Leds(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(v, ctx, d)
}

var GrayscaleFast80x160AvgThermoStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 80, H: 160, Sub: "avg-thermo"},
	p:  Params{BuildFn: buildGrayscaleFast80x160AvgThermo},
}

// buildGrayscaleFast80x160AvgThermo builds the grayscale-fast-80x160-avg-thermo style with the portraitavgthermo layout.
func buildGrayscaleFast80x160AvgThermo(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(v, ctx, d)
}

var GrayscaleFast80x160MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 80, H: 160, Sub: "minimal"},
	p:  Params{BuildFn: buildGrayscaleFast80x160Minimal},
}

// buildGrayscaleFast80x160Minimal builds the grayscale-fast-80x160-minimal style with the minimal layout.
func buildGrayscaleFast80x160Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var ColorSlow80x160ThermometerStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 80, H: 160, Sub: "thermometer"},
	p:  Params{BuildFn: buildColorSlow80x160Thermometer},
}

// buildColorSlow80x160Thermometer builds the color-slow-80x160-thermometer style with the portraitthermometer layout.
func buildColorSlow80x160Thermometer(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(v, ctx, d)
}

var ColorSlow80x160SparkStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 80, H: 160, Sub: "spark"},
	p:  Params{BuildFn: buildColorSlow80x160Spark},
}

// buildColorSlow80x160Spark builds the color-slow-80x160-spark style with the portraitspark layout.
func buildColorSlow80x160Spark(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(v, ctx, d)
}

var ColorSlow80x160HeatmapStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 80, H: 160, Sub: "heatmap"},
	p:  Params{BuildFn: buildColorSlow80x160Heatmap},
}

// buildColorSlow80x160Heatmap builds the color-slow-80x160-heatmap style with the portraitheatmap layout.
func buildColorSlow80x160Heatmap(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(v, ctx, d)
}

var ColorSlow80x160LEDsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 80, H: 160, Sub: "leds"},
	p:  Params{BuildFn: buildColorSlow80x160Leds},
}

// buildColorSlow80x160Leds builds the color-slow-80x160-leds style with the portraitleds layout.
func buildColorSlow80x160Leds(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(v, ctx, d)
}

var ColorSlow80x160AvgThermoStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 80, H: 160, Sub: "avg-thermo"},
	p:  Params{BuildFn: buildColorSlow80x160AvgThermo},
}

// buildColorSlow80x160AvgThermo builds the color-slow-80x160-avg-thermo style with the portraitavgthermo layout.
func buildColorSlow80x160AvgThermo(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(v, ctx, d)
}

var ColorSlow80x160MinimalStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 80, H: 160, Sub: "minimal"},
	p:  Params{BuildFn: buildColorSlow80x160Minimal},
}

// buildColorSlow80x160Minimal builds the color-slow-80x160-minimal style with the minimal layout.
func buildColorSlow80x160Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var ColorFast80x160ThermometerStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 80, H: 160, Sub: "thermometer"},
	p:  Params{BuildFn: buildColorFast80x160Thermometer},
}

// buildColorFast80x160Thermometer builds the color-fast-80x160-thermometer style with the portraitthermometer layout.
func buildColorFast80x160Thermometer(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(v, ctx, d)
}

var ColorFast80x160SparkStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 80, H: 160, Sub: "spark"},
	p:  Params{BuildFn: buildColorFast80x160Spark},
}

// buildColorFast80x160Spark builds the color-fast-80x160-spark style with the portraitspark layout.
func buildColorFast80x160Spark(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(v, ctx, d)
}

var ColorFast80x160HeatmapStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 80, H: 160, Sub: "heatmap"},
	p:  Params{BuildFn: buildColorFast80x160Heatmap},
}

// buildColorFast80x160Heatmap builds the color-fast-80x160-heatmap style with the portraitheatmap layout.
func buildColorFast80x160Heatmap(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(v, ctx, d)
}

var ColorFast80x160LEDsStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 80, H: 160, Sub: "leds"},
	p:  Params{BuildFn: buildColorFast80x160Leds},
}

// buildColorFast80x160Leds builds the color-fast-80x160-leds style with the portraitleds layout.
func buildColorFast80x160Leds(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(v, ctx, d)
}

var ColorFast80x160AvgThermoStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 80, H: 160, Sub: "avg-thermo"},
	p:  Params{BuildFn: buildColorFast80x160AvgThermo},
}

// buildColorFast80x160AvgThermo builds the color-fast-80x160-avg-thermo style with the portraitavgthermo layout.
func buildColorFast80x160AvgThermo(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(v, ctx, d)
}

var ColorFast80x160MinimalStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 80, H: 160, Sub: "minimal"},
	p:  Params{BuildFn: buildColorFast80x160Minimal},
}

// buildColorFast80x160Minimal builds the color-fast-80x160-minimal style with the minimal layout.
func buildColorFast80x160Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var MonoSlow80x160FansStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 80, H: 160, Sub: "fans"},
	p:  Params{BuildFn: buildMonoSlow80x160Fans},
}

// buildMonoSlow80x160Fans builds the mono-slow-80x160-fans style with the fans layout.
func buildMonoSlow80x160Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var GrayscaleSlow80x160FansStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 80, H: 160, Sub: "fans"},
	p:  Params{BuildFn: buildGrayscaleSlow80x160Fans},
}

// buildGrayscaleSlow80x160Fans builds the grayscale-slow-80x160-fans style with the fans layout.
func buildGrayscaleSlow80x160Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var GrayscaleFast80x160FansStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 80, H: 160, Sub: "fans"},
	p:  Params{BuildFn: buildGrayscaleFast80x160Fans},
}

// buildGrayscaleFast80x160Fans builds the grayscale-fast-80x160-fans style with the fans layout.
func buildGrayscaleFast80x160Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var ColorSlow80x160FansStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 80, H: 160, Sub: "fans"},
	p:  Params{BuildFn: buildColorSlow80x160Fans},
}

// buildColorSlow80x160Fans builds the color-slow-80x160-fans style with the fans layout.
func buildColorSlow80x160Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var ColorFast80x160FansStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 80, H: 160, Sub: "fans"},
	p:  Params{BuildFn: buildColorFast80x160Fans},
}

// buildColorFast80x160Fans builds the color-fast-80x160-fans style with the fans layout.
func buildColorFast80x160Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}
