package styles

import (
	"github.com/databeast/cyberhud/display/modes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
)

// Thermal style declarations for 300x400 panels.

var GrayscaleSlow300x400ThermometerStyle = def{
	name: "grayscale-slow-300x400-thermometer",
	reqs: style.SurfaceRequirements{MinWidth: 300, MinHeight: 400, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow300x400Thermometer},
}

// buildGrayscaleSlow300x400Thermometer builds the grayscale-slow-300x400-thermometer style with the portraitthermometer layout.
func buildGrayscaleSlow300x400Thermometer(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(snap, pol, ctx, d)
}

var GrayscaleSlow300x400SparkStyle = def{
	name: "grayscale-slow-300x400-spark",
	reqs: style.SurfaceRequirements{MinWidth: 300, MinHeight: 400, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow300x400Spark},
}

// buildGrayscaleSlow300x400Spark builds the grayscale-slow-300x400-spark style with the portraitspark layout.
func buildGrayscaleSlow300x400Spark(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(snap, pol, ctx, d)
}

var GrayscaleSlow300x400HeatmapStyle = def{
	name: "grayscale-slow-300x400-heatmap",
	reqs: style.SurfaceRequirements{MinWidth: 300, MinHeight: 400, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow300x400Heatmap},
}

// buildGrayscaleSlow300x400Heatmap builds the grayscale-slow-300x400-heatmap style with the portraitheatmap layout.
func buildGrayscaleSlow300x400Heatmap(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(snap, pol, ctx, d)
}

var GrayscaleSlow300x400LEDsStyle = def{
	name: "grayscale-slow-300x400-leds",
	reqs: style.SurfaceRequirements{MinWidth: 300, MinHeight: 400, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow300x400Leds},
}

// buildGrayscaleSlow300x400Leds builds the grayscale-slow-300x400-leds style with the portraitleds layout.
func buildGrayscaleSlow300x400Leds(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(snap, pol, ctx, d)
}

var GrayscaleSlow300x400AvgThermoStyle = def{
	name: "grayscale-slow-300x400-avg-thermo",
	reqs: style.SurfaceRequirements{MinWidth: 300, MinHeight: 400, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow300x400AvgThermo},
}

// buildGrayscaleSlow300x400AvgThermo builds the grayscale-slow-300x400-avg-thermo style with the portraitavgthermo layout.
func buildGrayscaleSlow300x400AvgThermo(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(snap, pol, ctx, d)
}

var GrayscaleSlow300x400MinimalStyle = def{
	name: "grayscale-slow-300x400-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 300, MinHeight: 400, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow300x400Minimal},
}

// buildGrayscaleSlow300x400Minimal builds the grayscale-slow-300x400-minimal style with the minimal layout.
func buildGrayscaleSlow300x400Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var ColorSlow300x400ThermometerStyle = def{
	name: "color-slow-300x400-thermometer",
	reqs: style.SurfaceRequirements{MinWidth: 300, MinHeight: 400, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow300x400Thermometer},
}

// buildColorSlow300x400Thermometer builds the color-slow-300x400-thermometer style with the portraitthermometer layout.
func buildColorSlow300x400Thermometer(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(snap, pol, ctx, d)
}

var ColorSlow300x400SparkStyle = def{
	name: "color-slow-300x400-spark",
	reqs: style.SurfaceRequirements{MinWidth: 300, MinHeight: 400, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow300x400Spark},
}

// buildColorSlow300x400Spark builds the color-slow-300x400-spark style with the portraitspark layout.
func buildColorSlow300x400Spark(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(snap, pol, ctx, d)
}

var ColorSlow300x400HeatmapStyle = def{
	name: "color-slow-300x400-heatmap",
	reqs: style.SurfaceRequirements{MinWidth: 300, MinHeight: 400, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow300x400Heatmap},
}

// buildColorSlow300x400Heatmap builds the color-slow-300x400-heatmap style with the portraitheatmap layout.
func buildColorSlow300x400Heatmap(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(snap, pol, ctx, d)
}

var ColorSlow300x400LEDsStyle = def{
	name: "color-slow-300x400-leds",
	reqs: style.SurfaceRequirements{MinWidth: 300, MinHeight: 400, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow300x400Leds},
}

// buildColorSlow300x400Leds builds the color-slow-300x400-leds style with the portraitleds layout.
func buildColorSlow300x400Leds(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(snap, pol, ctx, d)
}

var ColorSlow300x400AvgThermoStyle = def{
	name: "color-slow-300x400-avg-thermo",
	reqs: style.SurfaceRequirements{MinWidth: 300, MinHeight: 400, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow300x400AvgThermo},
}

// buildColorSlow300x400AvgThermo builds the color-slow-300x400-avg-thermo style with the portraitavgthermo layout.
func buildColorSlow300x400AvgThermo(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(snap, pol, ctx, d)
}

var ColorSlow300x400MinimalStyle = def{
	name: "color-slow-300x400-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 300, MinHeight: 400, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow300x400Minimal},
}

// buildColorSlow300x400Minimal builds the color-slow-300x400-minimal style with the minimal layout.
func buildColorSlow300x400Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}
