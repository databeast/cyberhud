package styles

import (
	"github.com/databeast/cyberhud/displaymodes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
)

// Thermal style declarations for 104x212 panels.

var GrayscaleSlow104x212ThermometerStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 104, H: 212, Sub: "thermometer"},
	p:  Params{BuildFn: buildGrayscaleSlow104x212Thermometer},
}

// buildGrayscaleSlow104x212Thermometer builds the grayscale-slow-104x212-thermometer style with the portraitthermometer layout.
func buildGrayscaleSlow104x212Thermometer(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(v, ctx, d)
}

var GrayscaleSlow104x212SparkStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 104, H: 212, Sub: "spark"},
	p:  Params{BuildFn: buildGrayscaleSlow104x212Spark},
}

// buildGrayscaleSlow104x212Spark builds the grayscale-slow-104x212-spark style with the portraitspark layout.
func buildGrayscaleSlow104x212Spark(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(v, ctx, d)
}

var GrayscaleSlow104x212HeatmapStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 104, H: 212, Sub: "heatmap"},
	p:  Params{BuildFn: buildGrayscaleSlow104x212Heatmap},
}

// buildGrayscaleSlow104x212Heatmap builds the grayscale-slow-104x212-heatmap style with the portraitheatmap layout.
func buildGrayscaleSlow104x212Heatmap(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(v, ctx, d)
}

var GrayscaleSlow104x212LEDsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 104, H: 212, Sub: "leds"},
	p:  Params{BuildFn: buildGrayscaleSlow104x212Leds},
}

// buildGrayscaleSlow104x212Leds builds the grayscale-slow-104x212-leds style with the portraitleds layout.
func buildGrayscaleSlow104x212Leds(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(v, ctx, d)
}

var GrayscaleSlow104x212AvgThermoStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 104, H: 212, Sub: "avg-thermo"},
	p:  Params{BuildFn: buildGrayscaleSlow104x212AvgThermo},
}

// buildGrayscaleSlow104x212AvgThermo builds the grayscale-slow-104x212-avg-thermo style with the portraitavgthermo layout.
func buildGrayscaleSlow104x212AvgThermo(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(v, ctx, d)
}

var GrayscaleSlow104x212MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 104, H: 212, Sub: "minimal"},
	p:  Params{BuildFn: buildGrayscaleSlow104x212Minimal},
}

// buildGrayscaleSlow104x212Minimal builds the grayscale-slow-104x212-minimal style with the minimal layout.
func buildGrayscaleSlow104x212Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var ColorSlow104x212ThermometerStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 104, H: 212, Sub: "thermometer"},
	p:  Params{BuildFn: buildColorSlow104x212Thermometer},
}

// buildColorSlow104x212Thermometer builds the color-slow-104x212-thermometer style with the portraitthermometer layout.
func buildColorSlow104x212Thermometer(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(v, ctx, d)
}

var ColorSlow104x212SparkStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 104, H: 212, Sub: "spark"},
	p:  Params{BuildFn: buildColorSlow104x212Spark},
}

// buildColorSlow104x212Spark builds the color-slow-104x212-spark style with the portraitspark layout.
func buildColorSlow104x212Spark(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(v, ctx, d)
}

var ColorSlow104x212HeatmapStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 104, H: 212, Sub: "heatmap"},
	p:  Params{BuildFn: buildColorSlow104x212Heatmap},
}

// buildColorSlow104x212Heatmap builds the color-slow-104x212-heatmap style with the portraitheatmap layout.
func buildColorSlow104x212Heatmap(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(v, ctx, d)
}

var ColorSlow104x212LEDsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 104, H: 212, Sub: "leds"},
	p:  Params{BuildFn: buildColorSlow104x212Leds},
}

// buildColorSlow104x212Leds builds the color-slow-104x212-leds style with the portraitleds layout.
func buildColorSlow104x212Leds(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(v, ctx, d)
}

var ColorSlow104x212AvgThermoStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 104, H: 212, Sub: "avg-thermo"},
	p:  Params{BuildFn: buildColorSlow104x212AvgThermo},
}

// buildColorSlow104x212AvgThermo builds the color-slow-104x212-avg-thermo style with the portraitavgthermo layout.
func buildColorSlow104x212AvgThermo(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(v, ctx, d)
}

var ColorSlow104x212MinimalStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 104, H: 212, Sub: "minimal"},
	p:  Params{BuildFn: buildColorSlow104x212Minimal},
}

// buildColorSlow104x212Minimal builds the color-slow-104x212-minimal style with the minimal layout.
func buildColorSlow104x212Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var GrayscaleSlow104x212FansStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 104, H: 212, Sub: "fans"},
	p:  Params{BuildFn: buildGrayscaleSlow104x212Fans},
}

// buildGrayscaleSlow104x212Fans builds the grayscale-slow-104x212-fans style with the fans layout.
func buildGrayscaleSlow104x212Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var ColorSlow104x212FansStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 104, H: 212, Sub: "fans"},
	p:  Params{BuildFn: buildColorSlow104x212Fans},
}

// buildColorSlow104x212Fans builds the color-slow-104x212-fans style with the fans layout.
func buildColorSlow104x212Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}
