package styles

import (
	"github.com/databeast/cyberhud/displaymodes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
)

// Thermal style declarations for 128x160 panels.

var MonoSlow128x160ThermometerStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 160, Sub: "thermometer"},
	p:  Params{BuildFn: buildMonoSlow128x160Thermometer},
}

// buildMonoSlow128x160Thermometer builds the mono-slow-128x160-thermometer style with the portraitthermometer layout.
func buildMonoSlow128x160Thermometer(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(v, ctx, d)
}

var MonoSlow128x160SparkStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 160, Sub: "spark"},
	p:  Params{BuildFn: buildMonoSlow128x160Spark},
}

// buildMonoSlow128x160Spark builds the mono-slow-128x160-spark style with the portraitspark layout.
func buildMonoSlow128x160Spark(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(v, ctx, d)
}

var MonoSlow128x160HeatmapStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 160, Sub: "heatmap"},
	p:  Params{BuildFn: buildMonoSlow128x160Heatmap},
}

// buildMonoSlow128x160Heatmap builds the mono-slow-128x160-heatmap style with the portraitheatmap layout.
func buildMonoSlow128x160Heatmap(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(v, ctx, d)
}

var MonoSlow128x160LEDsStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 160, Sub: "leds"},
	p:  Params{BuildFn: buildMonoSlow128x160Leds},
}

// buildMonoSlow128x160Leds builds the mono-slow-128x160-leds style with the portraitleds layout.
func buildMonoSlow128x160Leds(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(v, ctx, d)
}

var MonoSlow128x160AvgThermoStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 160, Sub: "avg-thermo"},
	p:  Params{BuildFn: buildMonoSlow128x160AvgThermo},
}

// buildMonoSlow128x160AvgThermo builds the mono-slow-128x160-avg-thermo style with the portraitavgthermo layout.
func buildMonoSlow128x160AvgThermo(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(v, ctx, d)
}

var MonoSlow128x160MinimalStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 160, Sub: "minimal"},
	p:  Params{BuildFn: buildMonoSlow128x160Minimal},
}

// buildMonoSlow128x160Minimal builds the mono-slow-128x160-minimal style with the minimal layout.
func buildMonoSlow128x160Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var GrayscaleSlow128x160ThermometerStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 160, Sub: "thermometer"},
	p:  Params{BuildFn: buildGrayscaleSlow128x160Thermometer},
}

// buildGrayscaleSlow128x160Thermometer builds the grayscale-slow-128x160-thermometer style with the portraitthermometer layout.
func buildGrayscaleSlow128x160Thermometer(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(v, ctx, d)
}

var GrayscaleSlow128x160SparkStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 160, Sub: "spark"},
	p:  Params{BuildFn: buildGrayscaleSlow128x160Spark},
}

// buildGrayscaleSlow128x160Spark builds the grayscale-slow-128x160-spark style with the portraitspark layout.
func buildGrayscaleSlow128x160Spark(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(v, ctx, d)
}

var GrayscaleSlow128x160HeatmapStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 160, Sub: "heatmap"},
	p:  Params{BuildFn: buildGrayscaleSlow128x160Heatmap},
}

// buildGrayscaleSlow128x160Heatmap builds the grayscale-slow-128x160-heatmap style with the portraitheatmap layout.
func buildGrayscaleSlow128x160Heatmap(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(v, ctx, d)
}

var GrayscaleSlow128x160LEDsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 160, Sub: "leds"},
	p:  Params{BuildFn: buildGrayscaleSlow128x160Leds},
}

// buildGrayscaleSlow128x160Leds builds the grayscale-slow-128x160-leds style with the portraitleds layout.
func buildGrayscaleSlow128x160Leds(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(v, ctx, d)
}

var GrayscaleSlow128x160AvgThermoStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 160, Sub: "avg-thermo"},
	p:  Params{BuildFn: buildGrayscaleSlow128x160AvgThermo},
}

// buildGrayscaleSlow128x160AvgThermo builds the grayscale-slow-128x160-avg-thermo style with the portraitavgthermo layout.
func buildGrayscaleSlow128x160AvgThermo(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(v, ctx, d)
}

var GrayscaleSlow128x160MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 160, Sub: "minimal"},
	p:  Params{BuildFn: buildGrayscaleSlow128x160Minimal},
}

// buildGrayscaleSlow128x160Minimal builds the grayscale-slow-128x160-minimal style with the minimal layout.
func buildGrayscaleSlow128x160Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var GrayscaleFast128x160ThermometerStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 160, Sub: "thermometer"},
	p:  Params{BuildFn: buildGrayscaleFast128x160Thermometer},
}

// buildGrayscaleFast128x160Thermometer builds the grayscale-fast-128x160-thermometer style with the portraitthermometer layout.
func buildGrayscaleFast128x160Thermometer(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(v, ctx, d)
}

var GrayscaleFast128x160SparkStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 160, Sub: "spark"},
	p:  Params{BuildFn: buildGrayscaleFast128x160Spark},
}

// buildGrayscaleFast128x160Spark builds the grayscale-fast-128x160-spark style with the portraitspark layout.
func buildGrayscaleFast128x160Spark(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(v, ctx, d)
}

var GrayscaleFast128x160HeatmapStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 160, Sub: "heatmap"},
	p:  Params{BuildFn: buildGrayscaleFast128x160Heatmap},
}

// buildGrayscaleFast128x160Heatmap builds the grayscale-fast-128x160-heatmap style with the portraitheatmap layout.
func buildGrayscaleFast128x160Heatmap(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(v, ctx, d)
}

var GrayscaleFast128x160LEDsStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 160, Sub: "leds"},
	p:  Params{BuildFn: buildGrayscaleFast128x160Leds},
}

// buildGrayscaleFast128x160Leds builds the grayscale-fast-128x160-leds style with the portraitleds layout.
func buildGrayscaleFast128x160Leds(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(v, ctx, d)
}

var GrayscaleFast128x160AvgThermoStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 160, Sub: "avg-thermo"},
	p:  Params{BuildFn: buildGrayscaleFast128x160AvgThermo},
}

// buildGrayscaleFast128x160AvgThermo builds the grayscale-fast-128x160-avg-thermo style with the portraitavgthermo layout.
func buildGrayscaleFast128x160AvgThermo(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(v, ctx, d)
}

var GrayscaleFast128x160MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 160, Sub: "minimal"},
	p:  Params{BuildFn: buildGrayscaleFast128x160Minimal},
}

// buildGrayscaleFast128x160Minimal builds the grayscale-fast-128x160-minimal style with the minimal layout.
func buildGrayscaleFast128x160Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var ColorSlow128x160ThermometerStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 160, Sub: "thermometer"},
	p:  Params{BuildFn: buildColorSlow128x160Thermometer},
}

// buildColorSlow128x160Thermometer builds the color-slow-128x160-thermometer style with the portraitthermometer layout.
func buildColorSlow128x160Thermometer(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(v, ctx, d)
}

var ColorSlow128x160SparkStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 160, Sub: "spark"},
	p:  Params{BuildFn: buildColorSlow128x160Spark},
}

// buildColorSlow128x160Spark builds the color-slow-128x160-spark style with the portraitspark layout.
func buildColorSlow128x160Spark(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(v, ctx, d)
}

var ColorSlow128x160HeatmapStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 160, Sub: "heatmap"},
	p:  Params{BuildFn: buildColorSlow128x160Heatmap},
}

// buildColorSlow128x160Heatmap builds the color-slow-128x160-heatmap style with the portraitheatmap layout.
func buildColorSlow128x160Heatmap(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(v, ctx, d)
}

var ColorSlow128x160LEDsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 160, Sub: "leds"},
	p:  Params{BuildFn: buildColorSlow128x160Leds},
}

// buildColorSlow128x160Leds builds the color-slow-128x160-leds style with the portraitleds layout.
func buildColorSlow128x160Leds(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(v, ctx, d)
}

var ColorSlow128x160AvgThermoStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 160, Sub: "avg-thermo"},
	p:  Params{BuildFn: buildColorSlow128x160AvgThermo},
}

// buildColorSlow128x160AvgThermo builds the color-slow-128x160-avg-thermo style with the portraitavgthermo layout.
func buildColorSlow128x160AvgThermo(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(v, ctx, d)
}

var ColorSlow128x160MinimalStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 160, Sub: "minimal"},
	p:  Params{BuildFn: buildColorSlow128x160Minimal},
}

// buildColorSlow128x160Minimal builds the color-slow-128x160-minimal style with the minimal layout.
func buildColorSlow128x160Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var ColorFast128x160ThermometerStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 160, Sub: "thermometer"},
	p:  Params{BuildFn: buildColorFast128x160Thermometer},
}

// buildColorFast128x160Thermometer builds the color-fast-128x160-thermometer style with the portraitthermometer layout.
func buildColorFast128x160Thermometer(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(v, ctx, d)
}

var ColorFast128x160OverviewStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 160, Sub: "overview"},
	p:  Params{BuildFn: buildColorFast128x160Overview},
}

// buildColorFast128x160Overview builds the color-fast-128x160-overview style with the overview layout.
func buildColorFast128x160Overview(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(v, ctx, d)
}

var ColorFast128x160SparkStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 160, Sub: "spark"},
	p:  Params{BuildFn: buildColorFast128x160Spark},
}

// buildColorFast128x160Spark builds the color-fast-128x160-spark style with the portraitspark layout.
func buildColorFast128x160Spark(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(v, ctx, d)
}

var ColorFast128x160HeatmapStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 160, Sub: "heatmap"},
	p:  Params{BuildFn: buildColorFast128x160Heatmap},
}

// buildColorFast128x160Heatmap builds the color-fast-128x160-heatmap style with the portraitheatmap layout.
func buildColorFast128x160Heatmap(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(v, ctx, d)
}

var ColorFast128x160LEDsStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 160, Sub: "leds"},
	p:  Params{BuildFn: buildColorFast128x160Leds},
}

// buildColorFast128x160Leds builds the color-fast-128x160-leds style with the portraitleds layout.
func buildColorFast128x160Leds(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(v, ctx, d)
}

var ColorFast128x160AvgThermoStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 160, Sub: "avg-thermo"},
	p:  Params{BuildFn: buildColorFast128x160AvgThermo},
}

// buildColorFast128x160AvgThermo builds the color-fast-128x160-avg-thermo style with the portraitavgthermo layout.
func buildColorFast128x160AvgThermo(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(v, ctx, d)
}

var ColorFast128x160MinimalStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 160, Sub: "minimal"},
	p:  Params{BuildFn: buildColorFast128x160Minimal},
}

// buildColorFast128x160Minimal builds the color-fast-128x160-minimal style with the minimal layout.
func buildColorFast128x160Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var MonoSlow128x160CompactStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 160, Sub: "compact"},
	p:  Params{BuildFn: buildMonoSlow128x160Compact},
}

// buildMonoSlow128x160Compact builds the mono-slow-128x160-compact style with the compact layout.
func buildMonoSlow128x160Compact(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(v, ctx, d)
}

var GrayscaleSlow128x160CompactStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 160, Sub: "compact"},
	p:  Params{BuildFn: buildGrayscaleSlow128x160Compact},
}

// buildGrayscaleSlow128x160Compact builds the grayscale-slow-128x160-compact style with the compact layout.
func buildGrayscaleSlow128x160Compact(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(v, ctx, d)
}

var GrayscaleFast128x160CompactStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 160, Sub: "compact"},
	p:  Params{BuildFn: buildGrayscaleFast128x160Compact},
}

// buildGrayscaleFast128x160Compact builds the grayscale-fast-128x160-compact style with the compact layout.
func buildGrayscaleFast128x160Compact(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(v, ctx, d)
}

var ColorSlow128x160CompactStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 160, Sub: "compact"},
	p:  Params{BuildFn: buildColorSlow128x160Compact},
}

// buildColorSlow128x160Compact builds the color-slow-128x160-compact style with the compact layout.
func buildColorSlow128x160Compact(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(v, ctx, d)
}

var ColorFast128x160CompactStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 160, Sub: "compact"},
	p:  Params{BuildFn: buildColorFast128x160Compact},
}

// buildColorFast128x160Compact builds the color-fast-128x160-compact style with the compact layout.
func buildColorFast128x160Compact(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(v, ctx, d)
}

var MonoSlow128x160FansStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 160, Sub: "fans"},
	p:  Params{BuildFn: buildMonoSlow128x160Fans},
}

// buildMonoSlow128x160Fans builds the mono-slow-128x160-fans style with the fans layout.
func buildMonoSlow128x160Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var GrayscaleSlow128x160FansStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 160, Sub: "fans"},
	p:  Params{BuildFn: buildGrayscaleSlow128x160Fans},
}

// buildGrayscaleSlow128x160Fans builds the grayscale-slow-128x160-fans style with the fans layout.
func buildGrayscaleSlow128x160Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var GrayscaleFast128x160FansStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 160, Sub: "fans"},
	p:  Params{BuildFn: buildGrayscaleFast128x160Fans},
}

// buildGrayscaleFast128x160Fans builds the grayscale-fast-128x160-fans style with the fans layout.
func buildGrayscaleFast128x160Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var ColorSlow128x160FansStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 160, Sub: "fans"},
	p:  Params{BuildFn: buildColorSlow128x160Fans},
}

// buildColorSlow128x160Fans builds the color-slow-128x160-fans style with the fans layout.
func buildColorSlow128x160Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var ColorFast128x160FansStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 160, Sub: "fans"},
	p:  Params{BuildFn: buildColorFast128x160Fans},
}

// buildColorFast128x160Fans builds the color-fast-128x160-fans style with the fans layout.
func buildColorFast128x160Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}
