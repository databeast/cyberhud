package styles

import (
	"github.com/databeast/cyberhud/displaymodes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
)

// Thermal style declarations for 320x480 panels.

var MonoSlow320x480ThermometerStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 320, H: 480, Sub: "thermometer"},
	p:  Params{BuildFn: buildMonoSlow320x480Thermometer},
}

// buildMonoSlow320x480Thermometer builds the mono-slow-320x480-thermometer style with the portraitthermometer layout.
func buildMonoSlow320x480Thermometer(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(v, ctx, d)
}

var MonoSlow320x480SparkStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 320, H: 480, Sub: "spark"},
	p:  Params{BuildFn: buildMonoSlow320x480Spark},
}

// buildMonoSlow320x480Spark builds the mono-slow-320x480-spark style with the portraitspark layout.
func buildMonoSlow320x480Spark(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(v, ctx, d)
}

var MonoSlow320x480HeatmapStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 320, H: 480, Sub: "heatmap"},
	p:  Params{BuildFn: buildMonoSlow320x480Heatmap},
}

// buildMonoSlow320x480Heatmap builds the mono-slow-320x480-heatmap style with the portraitheatmap layout.
func buildMonoSlow320x480Heatmap(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(v, ctx, d)
}

var MonoSlow320x480LEDsStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 320, H: 480, Sub: "leds"},
	p:  Params{BuildFn: buildMonoSlow320x480Leds},
}

// buildMonoSlow320x480Leds builds the mono-slow-320x480-leds style with the portraitleds layout.
func buildMonoSlow320x480Leds(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(v, ctx, d)
}

var MonoSlow320x480AvgThermoStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 320, H: 480, Sub: "avg-thermo"},
	p:  Params{BuildFn: buildMonoSlow320x480AvgThermo},
}

// buildMonoSlow320x480AvgThermo builds the mono-slow-320x480-avg-thermo style with the portraitavgthermo layout.
func buildMonoSlow320x480AvgThermo(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(v, ctx, d)
}

var MonoSlow320x480MinimalStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 320, H: 480, Sub: "minimal"},
	p:  Params{BuildFn: buildMonoSlow320x480Minimal},
}

// buildMonoSlow320x480Minimal builds the mono-slow-320x480-minimal style with the minimal layout.
func buildMonoSlow320x480Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var GrayscaleSlow320x480ThermometerStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 320, H: 480, Sub: "thermometer"},
	p:  Params{BuildFn: buildGrayscaleSlow320x480Thermometer},
}

// buildGrayscaleSlow320x480Thermometer builds the grayscale-slow-320x480-thermometer style with the portraitthermometer layout.
func buildGrayscaleSlow320x480Thermometer(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(v, ctx, d)
}

var GrayscaleSlow320x480SparkStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 320, H: 480, Sub: "spark"},
	p:  Params{BuildFn: buildGrayscaleSlow320x480Spark},
}

// buildGrayscaleSlow320x480Spark builds the grayscale-slow-320x480-spark style with the portraitspark layout.
func buildGrayscaleSlow320x480Spark(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(v, ctx, d)
}

var GrayscaleSlow320x480HeatmapStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 320, H: 480, Sub: "heatmap"},
	p:  Params{BuildFn: buildGrayscaleSlow320x480Heatmap},
}

// buildGrayscaleSlow320x480Heatmap builds the grayscale-slow-320x480-heatmap style with the portraitheatmap layout.
func buildGrayscaleSlow320x480Heatmap(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(v, ctx, d)
}

var GrayscaleSlow320x480LEDsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 320, H: 480, Sub: "leds"},
	p:  Params{BuildFn: buildGrayscaleSlow320x480Leds},
}

// buildGrayscaleSlow320x480Leds builds the grayscale-slow-320x480-leds style with the portraitleds layout.
func buildGrayscaleSlow320x480Leds(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(v, ctx, d)
}

var GrayscaleSlow320x480AvgThermoStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 320, H: 480, Sub: "avg-thermo"},
	p:  Params{BuildFn: buildGrayscaleSlow320x480AvgThermo},
}

// buildGrayscaleSlow320x480AvgThermo builds the grayscale-slow-320x480-avg-thermo style with the portraitavgthermo layout.
func buildGrayscaleSlow320x480AvgThermo(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(v, ctx, d)
}

var GrayscaleSlow320x480MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 320, H: 480, Sub: "minimal"},
	p:  Params{BuildFn: buildGrayscaleSlow320x480Minimal},
}

// buildGrayscaleSlow320x480Minimal builds the grayscale-slow-320x480-minimal style with the minimal layout.
func buildGrayscaleSlow320x480Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var GrayscaleFast320x480ThermometerStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 320, H: 480, Sub: "thermometer"},
	p:  Params{BuildFn: buildGrayscaleFast320x480Thermometer},
}

// buildGrayscaleFast320x480Thermometer builds the grayscale-fast-320x480-thermometer style with the portraitthermometer layout.
func buildGrayscaleFast320x480Thermometer(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(v, ctx, d)
}

var GrayscaleFast320x480SparkStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 320, H: 480, Sub: "spark"},
	p:  Params{BuildFn: buildGrayscaleFast320x480Spark},
}

// buildGrayscaleFast320x480Spark builds the grayscale-fast-320x480-spark style with the portraitspark layout.
func buildGrayscaleFast320x480Spark(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(v, ctx, d)
}

var GrayscaleFast320x480HeatmapStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 320, H: 480, Sub: "heatmap"},
	p:  Params{BuildFn: buildGrayscaleFast320x480Heatmap},
}

// buildGrayscaleFast320x480Heatmap builds the grayscale-fast-320x480-heatmap style with the portraitheatmap layout.
func buildGrayscaleFast320x480Heatmap(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(v, ctx, d)
}

var GrayscaleFast320x480LEDsStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 320, H: 480, Sub: "leds"},
	p:  Params{BuildFn: buildGrayscaleFast320x480Leds},
}

// buildGrayscaleFast320x480Leds builds the grayscale-fast-320x480-leds style with the portraitleds layout.
func buildGrayscaleFast320x480Leds(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(v, ctx, d)
}

var GrayscaleFast320x480AvgThermoStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 320, H: 480, Sub: "avg-thermo"},
	p:  Params{BuildFn: buildGrayscaleFast320x480AvgThermo},
}

// buildGrayscaleFast320x480AvgThermo builds the grayscale-fast-320x480-avg-thermo style with the portraitavgthermo layout.
func buildGrayscaleFast320x480AvgThermo(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(v, ctx, d)
}

var GrayscaleFast320x480MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 320, H: 480, Sub: "minimal"},
	p:  Params{BuildFn: buildGrayscaleFast320x480Minimal},
}

// buildGrayscaleFast320x480Minimal builds the grayscale-fast-320x480-minimal style with the minimal layout.
func buildGrayscaleFast320x480Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var ColorSlow320x480ThermometerStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 320, H: 480, Sub: "thermometer"},
	p:  Params{BuildFn: buildColorSlow320x480Thermometer},
}

// buildColorSlow320x480Thermometer builds the color-slow-320x480-thermometer style with the portraitthermometer layout.
func buildColorSlow320x480Thermometer(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(v, ctx, d)
}

var ColorSlow320x480SparkStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 320, H: 480, Sub: "spark"},
	p:  Params{BuildFn: buildColorSlow320x480Spark},
}

// buildColorSlow320x480Spark builds the color-slow-320x480-spark style with the portraitspark layout.
func buildColorSlow320x480Spark(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(v, ctx, d)
}

var ColorSlow320x480HeatmapStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 320, H: 480, Sub: "heatmap"},
	p:  Params{BuildFn: buildColorSlow320x480Heatmap},
}

// buildColorSlow320x480Heatmap builds the color-slow-320x480-heatmap style with the portraitheatmap layout.
func buildColorSlow320x480Heatmap(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(v, ctx, d)
}

var ColorSlow320x480LEDsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 320, H: 480, Sub: "leds"},
	p:  Params{BuildFn: buildColorSlow320x480Leds},
}

// buildColorSlow320x480Leds builds the color-slow-320x480-leds style with the portraitleds layout.
func buildColorSlow320x480Leds(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(v, ctx, d)
}

var ColorSlow320x480AvgThermoStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 320, H: 480, Sub: "avg-thermo"},
	p:  Params{BuildFn: buildColorSlow320x480AvgThermo},
}

// buildColorSlow320x480AvgThermo builds the color-slow-320x480-avg-thermo style with the portraitavgthermo layout.
func buildColorSlow320x480AvgThermo(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(v, ctx, d)
}

var ColorSlow320x480MinimalStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 320, H: 480, Sub: "minimal"},
	p:  Params{BuildFn: buildColorSlow320x480Minimal},
}

// buildColorSlow320x480Minimal builds the color-slow-320x480-minimal style with the minimal layout.
func buildColorSlow320x480Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var ColorFast320x480ThermometerStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 320, H: 480, Sub: "thermometer"},
	p:  Params{BuildFn: buildColorFast320x480Thermometer},
}

// buildColorFast320x480Thermometer builds the color-fast-320x480-thermometer style with the portraitthermometer layout.
func buildColorFast320x480Thermometer(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(v, ctx, d)
}

var ColorFast320x480SparkStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 320, H: 480, Sub: "spark"},
	p:  Params{BuildFn: buildColorFast320x480Spark},
}

// buildColorFast320x480Spark builds the color-fast-320x480-spark style with the portraitspark layout.
func buildColorFast320x480Spark(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(v, ctx, d)
}

var ColorFast320x480HeatmapStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 320, H: 480, Sub: "heatmap"},
	p:  Params{BuildFn: buildColorFast320x480Heatmap},
}

// buildColorFast320x480Heatmap builds the color-fast-320x480-heatmap style with the portraitheatmap layout.
func buildColorFast320x480Heatmap(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(v, ctx, d)
}

var ColorFast320x480LEDsStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 320, H: 480, Sub: "leds"},
	p:  Params{BuildFn: buildColorFast320x480Leds},
}

// buildColorFast320x480Leds builds the color-fast-320x480-leds style with the portraitleds layout.
func buildColorFast320x480Leds(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(v, ctx, d)
}

var ColorFast320x480AvgThermoStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 320, H: 480, Sub: "avg-thermo"},
	p:  Params{BuildFn: buildColorFast320x480AvgThermo},
}

// buildColorFast320x480AvgThermo builds the color-fast-320x480-avg-thermo style with the portraitavgthermo layout.
func buildColorFast320x480AvgThermo(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(v, ctx, d)
}

var ColorFast320x480MinimalStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 320, H: 480, Sub: "minimal"},
	p:  Params{BuildFn: buildColorFast320x480Minimal},
}

// buildColorFast320x480Minimal builds the color-fast-320x480-minimal style with the minimal layout.
func buildColorFast320x480Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var MonoSlow320x480FansStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 320, H: 480, Sub: "fans"},
	p:  Params{BuildFn: buildMonoSlow320x480Fans},
}

// buildMonoSlow320x480Fans builds the mono-slow-320x480-fans style with the fans layout.
func buildMonoSlow320x480Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var GrayscaleSlow320x480FansStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 320, H: 480, Sub: "fans"},
	p:  Params{BuildFn: buildGrayscaleSlow320x480Fans},
}

// buildGrayscaleSlow320x480Fans builds the grayscale-slow-320x480-fans style with the fans layout.
func buildGrayscaleSlow320x480Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var GrayscaleFast320x480FansStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 320, H: 480, Sub: "fans"},
	p:  Params{BuildFn: buildGrayscaleFast320x480Fans},
}

// buildGrayscaleFast320x480Fans builds the grayscale-fast-320x480-fans style with the fans layout.
func buildGrayscaleFast320x480Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var ColorSlow320x480FansStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 320, H: 480, Sub: "fans"},
	p:  Params{BuildFn: buildColorSlow320x480Fans},
}

// buildColorSlow320x480Fans builds the color-slow-320x480-fans style with the fans layout.
func buildColorSlow320x480Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var ColorFast320x480FansStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 320, H: 480, Sub: "fans"},
	p:  Params{BuildFn: buildColorFast320x480Fans},
}

// buildColorFast320x480Fans builds the color-fast-320x480-fans style with the fans layout.
func buildColorFast320x480Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}
