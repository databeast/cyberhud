package styles

import (
	"github.com/databeast/cyberhud/displaymodes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
)

// Thermal style declarations for 135x240 panels.

var MonoSlow135x240ThermometerStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 135, H: 240, Sub: "thermometer"},
	p:  Params{BuildFn: buildMonoSlow135x240Thermometer},
}

// buildMonoSlow135x240Thermometer builds the mono-slow-135x240-thermometer style with the portraitthermometer layout.
func buildMonoSlow135x240Thermometer(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(v, ctx, d)
}

var MonoSlow135x240SparkStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 135, H: 240, Sub: "spark"},
	p:  Params{BuildFn: buildMonoSlow135x240Spark},
}

// buildMonoSlow135x240Spark builds the mono-slow-135x240-spark style with the portraitspark layout.
func buildMonoSlow135x240Spark(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(v, ctx, d)
}

var MonoSlow135x240HeatmapStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 135, H: 240, Sub: "heatmap"},
	p:  Params{BuildFn: buildMonoSlow135x240Heatmap},
}

// buildMonoSlow135x240Heatmap builds the mono-slow-135x240-heatmap style with the portraitheatmap layout.
func buildMonoSlow135x240Heatmap(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(v, ctx, d)
}

var MonoSlow135x240LEDsStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 135, H: 240, Sub: "leds"},
	p:  Params{BuildFn: buildMonoSlow135x240Leds},
}

// buildMonoSlow135x240Leds builds the mono-slow-135x240-leds style with the portraitleds layout.
func buildMonoSlow135x240Leds(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(v, ctx, d)
}

var MonoSlow135x240AvgThermoStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 135, H: 240, Sub: "avg-thermo"},
	p:  Params{BuildFn: buildMonoSlow135x240AvgThermo},
}

// buildMonoSlow135x240AvgThermo builds the mono-slow-135x240-avg-thermo style with the portraitavgthermo layout.
func buildMonoSlow135x240AvgThermo(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(v, ctx, d)
}

var MonoSlow135x240MinimalStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 135, H: 240, Sub: "minimal"},
	p:  Params{BuildFn: buildMonoSlow135x240Minimal},
}

// buildMonoSlow135x240Minimal builds the mono-slow-135x240-minimal style with the minimal layout.
func buildMonoSlow135x240Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var GrayscaleSlow135x240ThermometerStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 135, H: 240, Sub: "thermometer"},
	p:  Params{BuildFn: buildGrayscaleSlow135x240Thermometer},
}

// buildGrayscaleSlow135x240Thermometer builds the grayscale-slow-135x240-thermometer style with the portraitthermometer layout.
func buildGrayscaleSlow135x240Thermometer(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(v, ctx, d)
}

var GrayscaleSlow135x240SparkStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 135, H: 240, Sub: "spark"},
	p:  Params{BuildFn: buildGrayscaleSlow135x240Spark},
}

// buildGrayscaleSlow135x240Spark builds the grayscale-slow-135x240-spark style with the portraitspark layout.
func buildGrayscaleSlow135x240Spark(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(v, ctx, d)
}

var GrayscaleSlow135x240HeatmapStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 135, H: 240, Sub: "heatmap"},
	p:  Params{BuildFn: buildGrayscaleSlow135x240Heatmap},
}

// buildGrayscaleSlow135x240Heatmap builds the grayscale-slow-135x240-heatmap style with the portraitheatmap layout.
func buildGrayscaleSlow135x240Heatmap(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(v, ctx, d)
}

var GrayscaleSlow135x240LEDsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 135, H: 240, Sub: "leds"},
	p:  Params{BuildFn: buildGrayscaleSlow135x240Leds},
}

// buildGrayscaleSlow135x240Leds builds the grayscale-slow-135x240-leds style with the portraitleds layout.
func buildGrayscaleSlow135x240Leds(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(v, ctx, d)
}

var GrayscaleSlow135x240AvgThermoStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 135, H: 240, Sub: "avg-thermo"},
	p:  Params{BuildFn: buildGrayscaleSlow135x240AvgThermo},
}

// buildGrayscaleSlow135x240AvgThermo builds the grayscale-slow-135x240-avg-thermo style with the portraitavgthermo layout.
func buildGrayscaleSlow135x240AvgThermo(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(v, ctx, d)
}

var GrayscaleSlow135x240MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 135, H: 240, Sub: "minimal"},
	p:  Params{BuildFn: buildGrayscaleSlow135x240Minimal},
}

// buildGrayscaleSlow135x240Minimal builds the grayscale-slow-135x240-minimal style with the minimal layout.
func buildGrayscaleSlow135x240Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var GrayscaleFast135x240ThermometerStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 135, H: 240, Sub: "thermometer"},
	p:  Params{BuildFn: buildGrayscaleFast135x240Thermometer},
}

// buildGrayscaleFast135x240Thermometer builds the grayscale-fast-135x240-thermometer style with the portraitthermometer layout.
func buildGrayscaleFast135x240Thermometer(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(v, ctx, d)
}

var GrayscaleFast135x240SparkStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 135, H: 240, Sub: "spark"},
	p:  Params{BuildFn: buildGrayscaleFast135x240Spark},
}

// buildGrayscaleFast135x240Spark builds the grayscale-fast-135x240-spark style with the portraitspark layout.
func buildGrayscaleFast135x240Spark(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(v, ctx, d)
}

var GrayscaleFast135x240HeatmapStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 135, H: 240, Sub: "heatmap"},
	p:  Params{BuildFn: buildGrayscaleFast135x240Heatmap},
}

// buildGrayscaleFast135x240Heatmap builds the grayscale-fast-135x240-heatmap style with the portraitheatmap layout.
func buildGrayscaleFast135x240Heatmap(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(v, ctx, d)
}

var GrayscaleFast135x240LEDsStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 135, H: 240, Sub: "leds"},
	p:  Params{BuildFn: buildGrayscaleFast135x240Leds},
}

// buildGrayscaleFast135x240Leds builds the grayscale-fast-135x240-leds style with the portraitleds layout.
func buildGrayscaleFast135x240Leds(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(v, ctx, d)
}

var GrayscaleFast135x240AvgThermoStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 135, H: 240, Sub: "avg-thermo"},
	p:  Params{BuildFn: buildGrayscaleFast135x240AvgThermo},
}

// buildGrayscaleFast135x240AvgThermo builds the grayscale-fast-135x240-avg-thermo style with the portraitavgthermo layout.
func buildGrayscaleFast135x240AvgThermo(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(v, ctx, d)
}

var GrayscaleFast135x240MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 135, H: 240, Sub: "minimal"},
	p:  Params{BuildFn: buildGrayscaleFast135x240Minimal},
}

// buildGrayscaleFast135x240Minimal builds the grayscale-fast-135x240-minimal style with the minimal layout.
func buildGrayscaleFast135x240Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var ColorSlow135x240ThermometerStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 135, H: 240, Sub: "thermometer"},
	p:  Params{BuildFn: buildColorSlow135x240Thermometer},
}

// buildColorSlow135x240Thermometer builds the color-slow-135x240-thermometer style with the portraitthermometer layout.
func buildColorSlow135x240Thermometer(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(v, ctx, d)
}

var ColorSlow135x240SparkStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 135, H: 240, Sub: "spark"},
	p:  Params{BuildFn: buildColorSlow135x240Spark},
}

// buildColorSlow135x240Spark builds the color-slow-135x240-spark style with the portraitspark layout.
func buildColorSlow135x240Spark(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(v, ctx, d)
}

var ColorSlow135x240HeatmapStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 135, H: 240, Sub: "heatmap"},
	p:  Params{BuildFn: buildColorSlow135x240Heatmap},
}

// buildColorSlow135x240Heatmap builds the color-slow-135x240-heatmap style with the portraitheatmap layout.
func buildColorSlow135x240Heatmap(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(v, ctx, d)
}

var ColorSlow135x240LEDsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 135, H: 240, Sub: "leds"},
	p:  Params{BuildFn: buildColorSlow135x240Leds},
}

// buildColorSlow135x240Leds builds the color-slow-135x240-leds style with the portraitleds layout.
func buildColorSlow135x240Leds(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(v, ctx, d)
}

var ColorSlow135x240AvgThermoStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 135, H: 240, Sub: "avg-thermo"},
	p:  Params{BuildFn: buildColorSlow135x240AvgThermo},
}

// buildColorSlow135x240AvgThermo builds the color-slow-135x240-avg-thermo style with the portraitavgthermo layout.
func buildColorSlow135x240AvgThermo(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(v, ctx, d)
}

var ColorSlow135x240MinimalStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 135, H: 240, Sub: "minimal"},
	p:  Params{BuildFn: buildColorSlow135x240Minimal},
}

// buildColorSlow135x240Minimal builds the color-slow-135x240-minimal style with the minimal layout.
func buildColorSlow135x240Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var ColorFast135x240ThermometerStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 135, H: 240, Sub: "thermometer"},
	p:  Params{BuildFn: buildColorFast135x240Thermometer},
}

// buildColorFast135x240Thermometer builds the color-fast-135x240-thermometer style with the portraitthermometer layout.
func buildColorFast135x240Thermometer(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(v, ctx, d)
}

var ColorFast135x240SparkStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 135, H: 240, Sub: "spark"},
	p:  Params{BuildFn: buildColorFast135x240Spark},
}

// buildColorFast135x240Spark builds the color-fast-135x240-spark style with the portraitspark layout.
func buildColorFast135x240Spark(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(v, ctx, d)
}

var ColorFast135x240HeatmapStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 135, H: 240, Sub: "heatmap"},
	p:  Params{BuildFn: buildColorFast135x240Heatmap},
}

// buildColorFast135x240Heatmap builds the color-fast-135x240-heatmap style with the portraitheatmap layout.
func buildColorFast135x240Heatmap(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(v, ctx, d)
}

var ColorFast135x240LEDsStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 135, H: 240, Sub: "leds"},
	p:  Params{BuildFn: buildColorFast135x240Leds},
}

// buildColorFast135x240Leds builds the color-fast-135x240-leds style with the portraitleds layout.
func buildColorFast135x240Leds(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(v, ctx, d)
}

var ColorFast135x240AvgThermoStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 135, H: 240, Sub: "avg-thermo"},
	p:  Params{BuildFn: buildColorFast135x240AvgThermo},
}

// buildColorFast135x240AvgThermo builds the color-fast-135x240-avg-thermo style with the portraitavgthermo layout.
func buildColorFast135x240AvgThermo(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(v, ctx, d)
}

var ColorFast135x240MinimalStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 135, H: 240, Sub: "minimal"},
	p:  Params{BuildFn: buildColorFast135x240Minimal},
}

// buildColorFast135x240Minimal builds the color-fast-135x240-minimal style with the minimal layout.
func buildColorFast135x240Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var MonoSlow135x240CompactStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 135, H: 240, Sub: "compact"},
	p:  Params{BuildFn: buildMonoSlow135x240Compact},
}

// buildMonoSlow135x240Compact builds the mono-slow-135x240-compact style with the compact layout.
func buildMonoSlow135x240Compact(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(v, ctx, d)
}

var GrayscaleSlow135x240CompactStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 135, H: 240, Sub: "compact"},
	p:  Params{BuildFn: buildGrayscaleSlow135x240Compact},
}

// buildGrayscaleSlow135x240Compact builds the grayscale-slow-135x240-compact style with the compact layout.
func buildGrayscaleSlow135x240Compact(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(v, ctx, d)
}

var GrayscaleFast135x240CompactStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 135, H: 240, Sub: "compact"},
	p:  Params{BuildFn: buildGrayscaleFast135x240Compact},
}

// buildGrayscaleFast135x240Compact builds the grayscale-fast-135x240-compact style with the compact layout.
func buildGrayscaleFast135x240Compact(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(v, ctx, d)
}

var ColorSlow135x240CompactStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 135, H: 240, Sub: "compact"},
	p:  Params{BuildFn: buildColorSlow135x240Compact},
}

// buildColorSlow135x240Compact builds the color-slow-135x240-compact style with the compact layout.
func buildColorSlow135x240Compact(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(v, ctx, d)
}

var ColorFast135x240CompactStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 135, H: 240, Sub: "compact"},
	p:  Params{BuildFn: buildColorFast135x240Compact},
}

// buildColorFast135x240Compact builds the color-fast-135x240-compact style with the compact layout.
func buildColorFast135x240Compact(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(v, ctx, d)
}

var MonoSlow135x240FansStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 135, H: 240, Sub: "fans"},
	p:  Params{BuildFn: buildMonoSlow135x240Fans},
}

// buildMonoSlow135x240Fans builds the mono-slow-135x240-fans style with the fans layout.
func buildMonoSlow135x240Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var GrayscaleSlow135x240FansStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 135, H: 240, Sub: "fans"},
	p:  Params{BuildFn: buildGrayscaleSlow135x240Fans},
}

// buildGrayscaleSlow135x240Fans builds the grayscale-slow-135x240-fans style with the fans layout.
func buildGrayscaleSlow135x240Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var GrayscaleFast135x240FansStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 135, H: 240, Sub: "fans"},
	p:  Params{BuildFn: buildGrayscaleFast135x240Fans},
}

// buildGrayscaleFast135x240Fans builds the grayscale-fast-135x240-fans style with the fans layout.
func buildGrayscaleFast135x240Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var ColorSlow135x240FansStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 135, H: 240, Sub: "fans"},
	p:  Params{BuildFn: buildColorSlow135x240Fans},
}

// buildColorSlow135x240Fans builds the color-slow-135x240-fans style with the fans layout.
func buildColorSlow135x240Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var ColorFast135x240FansStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 135, H: 240, Sub: "fans"},
	p:  Params{BuildFn: buildColorFast135x240Fans},
}

// buildColorFast135x240Fans builds the color-fast-135x240-fans style with the fans layout.
func buildColorFast135x240Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}
