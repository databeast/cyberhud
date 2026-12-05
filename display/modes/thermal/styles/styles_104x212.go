package styles

import (
	"github.com/databeast/cyberhud/display/modes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
)

// Thermal style declarations for 104x212 panels.

var GrayscaleSlow104x212ThermometerStyle = def{
	name: "grayscale-slow-104x212-thermometer",
	reqs: style.SurfaceRequirements{MinWidth: 104, MinHeight: 212, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow104x212Thermometer},
}

// buildGrayscaleSlow104x212Thermometer builds the grayscale-slow-104x212-thermometer style with the portraitthermometer layout.
func buildGrayscaleSlow104x212Thermometer(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(snap, pol, ctx, d)
}

var GrayscaleSlow104x212SparkStyle = def{
	name: "grayscale-slow-104x212-spark",
	reqs: style.SurfaceRequirements{MinWidth: 104, MinHeight: 212, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow104x212Spark},
}

// buildGrayscaleSlow104x212Spark builds the grayscale-slow-104x212-spark style with the portraitspark layout.
func buildGrayscaleSlow104x212Spark(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(snap, pol, ctx, d)
}

var GrayscaleSlow104x212HeatmapStyle = def{
	name: "grayscale-slow-104x212-heatmap",
	reqs: style.SurfaceRequirements{MinWidth: 104, MinHeight: 212, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow104x212Heatmap},
}

// buildGrayscaleSlow104x212Heatmap builds the grayscale-slow-104x212-heatmap style with the portraitheatmap layout.
func buildGrayscaleSlow104x212Heatmap(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(snap, pol, ctx, d)
}

var GrayscaleSlow104x212LEDsStyle = def{
	name: "grayscale-slow-104x212-leds",
	reqs: style.SurfaceRequirements{MinWidth: 104, MinHeight: 212, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow104x212Leds},
}

// buildGrayscaleSlow104x212Leds builds the grayscale-slow-104x212-leds style with the portraitleds layout.
func buildGrayscaleSlow104x212Leds(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(snap, pol, ctx, d)
}

var GrayscaleSlow104x212AvgThermoStyle = def{
	name: "grayscale-slow-104x212-avg-thermo",
	reqs: style.SurfaceRequirements{MinWidth: 104, MinHeight: 212, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow104x212AvgThermo},
}

// buildGrayscaleSlow104x212AvgThermo builds the grayscale-slow-104x212-avg-thermo style with the portraitavgthermo layout.
func buildGrayscaleSlow104x212AvgThermo(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(snap, pol, ctx, d)
}

var GrayscaleSlow104x212MinimalStyle = def{
	name: "grayscale-slow-104x212-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 104, MinHeight: 212, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow104x212Minimal},
}

// buildGrayscaleSlow104x212Minimal builds the grayscale-slow-104x212-minimal style with the minimal layout.
func buildGrayscaleSlow104x212Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var ColorSlow104x212ThermometerStyle = def{
	name: "color-slow-104x212-thermometer",
	reqs: style.SurfaceRequirements{MinWidth: 104, MinHeight: 212, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow104x212Thermometer},
}

// buildColorSlow104x212Thermometer builds the color-slow-104x212-thermometer style with the portraitthermometer layout.
func buildColorSlow104x212Thermometer(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(snap, pol, ctx, d)
}

var ColorSlow104x212SparkStyle = def{
	name: "color-slow-104x212-spark",
	reqs: style.SurfaceRequirements{MinWidth: 104, MinHeight: 212, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow104x212Spark},
}

// buildColorSlow104x212Spark builds the color-slow-104x212-spark style with the portraitspark layout.
func buildColorSlow104x212Spark(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(snap, pol, ctx, d)
}

var ColorSlow104x212HeatmapStyle = def{
	name: "color-slow-104x212-heatmap",
	reqs: style.SurfaceRequirements{MinWidth: 104, MinHeight: 212, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow104x212Heatmap},
}

// buildColorSlow104x212Heatmap builds the color-slow-104x212-heatmap style with the portraitheatmap layout.
func buildColorSlow104x212Heatmap(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(snap, pol, ctx, d)
}

var ColorSlow104x212LEDsStyle = def{
	name: "color-slow-104x212-leds",
	reqs: style.SurfaceRequirements{MinWidth: 104, MinHeight: 212, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow104x212Leds},
}

// buildColorSlow104x212Leds builds the color-slow-104x212-leds style with the portraitleds layout.
func buildColorSlow104x212Leds(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(snap, pol, ctx, d)
}

var ColorSlow104x212AvgThermoStyle = def{
	name: "color-slow-104x212-avg-thermo",
	reqs: style.SurfaceRequirements{MinWidth: 104, MinHeight: 212, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow104x212AvgThermo},
}

// buildColorSlow104x212AvgThermo builds the color-slow-104x212-avg-thermo style with the portraitavgthermo layout.
func buildColorSlow104x212AvgThermo(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(snap, pol, ctx, d)
}

var ColorSlow104x212MinimalStyle = def{
	name: "color-slow-104x212-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 104, MinHeight: 212, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow104x212Minimal},
}

// buildColorSlow104x212Minimal builds the color-slow-104x212-minimal style with the minimal layout.
func buildColorSlow104x212Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}
