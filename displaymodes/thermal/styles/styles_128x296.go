package styles

import (
	"github.com/databeast/cyberhud/displaymodes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
)

// Thermal style declarations for 128x296 panels.

var GrayscaleSlow128x296ThermometerStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 296, Sub: "thermometer"},
	p:  Params{BuildFn: buildGrayscaleSlow128x296Thermometer},
}

// buildGrayscaleSlow128x296Thermometer builds the grayscale-slow-128x296-thermometer style with the portraitthermometer layout.
func buildGrayscaleSlow128x296Thermometer(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(v, ctx, d)
}

var GrayscaleSlow128x296SparkStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 296, Sub: "spark"},
	p:  Params{BuildFn: buildGrayscaleSlow128x296Spark},
}

// buildGrayscaleSlow128x296Spark builds the grayscale-slow-128x296-spark style with the portraitspark layout.
func buildGrayscaleSlow128x296Spark(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(v, ctx, d)
}

var GrayscaleSlow128x296HeatmapStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 296, Sub: "heatmap"},
	p:  Params{BuildFn: buildGrayscaleSlow128x296Heatmap},
}

// buildGrayscaleSlow128x296Heatmap builds the grayscale-slow-128x296-heatmap style with the portraitheatmap layout.
func buildGrayscaleSlow128x296Heatmap(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(v, ctx, d)
}

var GrayscaleSlow128x296LEDsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 296, Sub: "leds"},
	p:  Params{BuildFn: buildGrayscaleSlow128x296Leds},
}

// buildGrayscaleSlow128x296Leds builds the grayscale-slow-128x296-leds style with the portraitleds layout.
func buildGrayscaleSlow128x296Leds(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(v, ctx, d)
}

var GrayscaleSlow128x296AvgThermoStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 296, Sub: "avg-thermo"},
	p:  Params{BuildFn: buildGrayscaleSlow128x296AvgThermo},
}

// buildGrayscaleSlow128x296AvgThermo builds the grayscale-slow-128x296-avg-thermo style with the portraitavgthermo layout.
func buildGrayscaleSlow128x296AvgThermo(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(v, ctx, d)
}

var GrayscaleSlow128x296MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 296, Sub: "minimal"},
	p:  Params{BuildFn: buildGrayscaleSlow128x296Minimal},
}

// buildGrayscaleSlow128x296Minimal builds the grayscale-slow-128x296-minimal style with the minimal layout.
func buildGrayscaleSlow128x296Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var ColorSlow128x296ThermometerStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 296, Sub: "thermometer"},
	p:  Params{BuildFn: buildColorSlow128x296Thermometer},
}

// buildColorSlow128x296Thermometer builds the color-slow-128x296-thermometer style with the portraitthermometer layout.
func buildColorSlow128x296Thermometer(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(v, ctx, d)
}

var ColorSlow128x296SparkStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 296, Sub: "spark"},
	p:  Params{BuildFn: buildColorSlow128x296Spark},
}

// buildColorSlow128x296Spark builds the color-slow-128x296-spark style with the portraitspark layout.
func buildColorSlow128x296Spark(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(v, ctx, d)
}

var ColorSlow128x296HeatmapStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 296, Sub: "heatmap"},
	p:  Params{BuildFn: buildColorSlow128x296Heatmap},
}

// buildColorSlow128x296Heatmap builds the color-slow-128x296-heatmap style with the portraitheatmap layout.
func buildColorSlow128x296Heatmap(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(v, ctx, d)
}

var ColorSlow128x296LEDsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 296, Sub: "leds"},
	p:  Params{BuildFn: buildColorSlow128x296Leds},
}

// buildColorSlow128x296Leds builds the color-slow-128x296-leds style with the portraitleds layout.
func buildColorSlow128x296Leds(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(v, ctx, d)
}

var ColorSlow128x296AvgThermoStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 296, Sub: "avg-thermo"},
	p:  Params{BuildFn: buildColorSlow128x296AvgThermo},
}

// buildColorSlow128x296AvgThermo builds the color-slow-128x296-avg-thermo style with the portraitavgthermo layout.
func buildColorSlow128x296AvgThermo(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(v, ctx, d)
}

var ColorSlow128x296MinimalStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 296, Sub: "minimal"},
	p:  Params{BuildFn: buildColorSlow128x296Minimal},
}

// buildColorSlow128x296Minimal builds the color-slow-128x296-minimal style with the minimal layout.
func buildColorSlow128x296Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var GrayscaleSlow128x296CompactStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 296, Sub: "compact"},
	p:  Params{BuildFn: buildGrayscaleSlow128x296Compact},
}

// buildGrayscaleSlow128x296Compact builds the grayscale-slow-128x296-compact style with the compact layout.
func buildGrayscaleSlow128x296Compact(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(v, ctx, d)
}

var ColorSlow128x296CompactStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 296, Sub: "compact"},
	p:  Params{BuildFn: buildColorSlow128x296Compact},
}

// buildColorSlow128x296Compact builds the color-slow-128x296-compact style with the compact layout.
func buildColorSlow128x296Compact(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(v, ctx, d)
}

var GrayscaleSlow128x296FansStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 296, Sub: "fans"},
	p:  Params{BuildFn: buildGrayscaleSlow128x296Fans},
}

// buildGrayscaleSlow128x296Fans builds the grayscale-slow-128x296-fans style with the fans layout.
func buildGrayscaleSlow128x296Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var ColorSlow128x296FansStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 296, Sub: "fans"},
	p:  Params{BuildFn: buildColorSlow128x296Fans},
}

// buildColorSlow128x296Fans builds the color-slow-128x296-fans style with the fans layout.
func buildColorSlow128x296Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}
