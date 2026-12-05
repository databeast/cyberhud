package styles

import (
	"github.com/databeast/cyberhud/display/modes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
)

// Thermal style declarations for 176x264 panels.

var GrayscaleSlow176x264ThermometerStyle = def{
	name: "grayscale-slow-176x264-thermometer",
	reqs: style.SurfaceRequirements{MinWidth: 176, MinHeight: 264, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow176x264Thermometer},
}

// buildGrayscaleSlow176x264Thermometer builds the grayscale-slow-176x264-thermometer style with the portraitthermometer layout.
func buildGrayscaleSlow176x264Thermometer(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(snap, pol, ctx, d)
}

var GrayscaleSlow176x264SparkStyle = def{
	name: "grayscale-slow-176x264-spark",
	reqs: style.SurfaceRequirements{MinWidth: 176, MinHeight: 264, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow176x264Spark},
}

// buildGrayscaleSlow176x264Spark builds the grayscale-slow-176x264-spark style with the portraitspark layout.
func buildGrayscaleSlow176x264Spark(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(snap, pol, ctx, d)
}

var GrayscaleSlow176x264HeatmapStyle = def{
	name: "grayscale-slow-176x264-heatmap",
	reqs: style.SurfaceRequirements{MinWidth: 176, MinHeight: 264, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow176x264Heatmap},
}

// buildGrayscaleSlow176x264Heatmap builds the grayscale-slow-176x264-heatmap style with the portraitheatmap layout.
func buildGrayscaleSlow176x264Heatmap(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(snap, pol, ctx, d)
}

var GrayscaleSlow176x264LEDsStyle = def{
	name: "grayscale-slow-176x264-leds",
	reqs: style.SurfaceRequirements{MinWidth: 176, MinHeight: 264, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow176x264Leds},
}

// buildGrayscaleSlow176x264Leds builds the grayscale-slow-176x264-leds style with the portraitleds layout.
func buildGrayscaleSlow176x264Leds(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(snap, pol, ctx, d)
}

var GrayscaleSlow176x264AvgThermoStyle = def{
	name: "grayscale-slow-176x264-avg-thermo",
	reqs: style.SurfaceRequirements{MinWidth: 176, MinHeight: 264, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow176x264AvgThermo},
}

// buildGrayscaleSlow176x264AvgThermo builds the grayscale-slow-176x264-avg-thermo style with the portraitavgthermo layout.
func buildGrayscaleSlow176x264AvgThermo(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(snap, pol, ctx, d)
}

var GrayscaleSlow176x264MinimalStyle = def{
	name: "grayscale-slow-176x264-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 176, MinHeight: 264, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow176x264Minimal},
}

// buildGrayscaleSlow176x264Minimal builds the grayscale-slow-176x264-minimal style with the minimal layout.
func buildGrayscaleSlow176x264Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var ColorSlow176x264ThermometerStyle = def{
	name: "color-slow-176x264-thermometer",
	reqs: style.SurfaceRequirements{MinWidth: 176, MinHeight: 264, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow176x264Thermometer},
}

// buildColorSlow176x264Thermometer builds the color-slow-176x264-thermometer style with the portraitthermometer layout.
func buildColorSlow176x264Thermometer(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(snap, pol, ctx, d)
}

var ColorSlow176x264SparkStyle = def{
	name: "color-slow-176x264-spark",
	reqs: style.SurfaceRequirements{MinWidth: 176, MinHeight: 264, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow176x264Spark},
}

// buildColorSlow176x264Spark builds the color-slow-176x264-spark style with the portraitspark layout.
func buildColorSlow176x264Spark(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(snap, pol, ctx, d)
}

var ColorSlow176x264HeatmapStyle = def{
	name: "color-slow-176x264-heatmap",
	reqs: style.SurfaceRequirements{MinWidth: 176, MinHeight: 264, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow176x264Heatmap},
}

// buildColorSlow176x264Heatmap builds the color-slow-176x264-heatmap style with the portraitheatmap layout.
func buildColorSlow176x264Heatmap(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(snap, pol, ctx, d)
}

var ColorSlow176x264LEDsStyle = def{
	name: "color-slow-176x264-leds",
	reqs: style.SurfaceRequirements{MinWidth: 176, MinHeight: 264, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow176x264Leds},
}

// buildColorSlow176x264Leds builds the color-slow-176x264-leds style with the portraitleds layout.
func buildColorSlow176x264Leds(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(snap, pol, ctx, d)
}

var ColorSlow176x264AvgThermoStyle = def{
	name: "color-slow-176x264-avg-thermo",
	reqs: style.SurfaceRequirements{MinWidth: 176, MinHeight: 264, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow176x264AvgThermo},
}

// buildColorSlow176x264AvgThermo builds the color-slow-176x264-avg-thermo style with the portraitavgthermo layout.
func buildColorSlow176x264AvgThermo(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(snap, pol, ctx, d)
}

var ColorSlow176x264MinimalStyle = def{
	name: "color-slow-176x264-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 176, MinHeight: 264, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow176x264Minimal},
}

// buildColorSlow176x264Minimal builds the color-slow-176x264-minimal style with the minimal layout.
func buildColorSlow176x264Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var GrayscaleSlow176x264CompactStyle = def{
	name: "grayscale-slow-176x264-compact",
	reqs: style.SurfaceRequirements{MinWidth: 176, MinHeight: 264, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow176x264Compact},
}

// buildGrayscaleSlow176x264Compact builds the grayscale-slow-176x264-compact style with the compact layout.
func buildGrayscaleSlow176x264Compact(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(snap, pol, ctx, d)
}

var ColorSlow176x264CompactStyle = def{
	name: "color-slow-176x264-compact",
	reqs: style.SurfaceRequirements{MinWidth: 176, MinHeight: 264, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow176x264Compact},
}

// buildColorSlow176x264Compact builds the color-slow-176x264-compact style with the compact layout.
func buildColorSlow176x264Compact(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(snap, pol, ctx, d)
}
