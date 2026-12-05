package styles

import (
	"github.com/databeast/cyberhud/display/modes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
)

// Thermal style declarations for 128x296 panels.

var GrayscaleSlow128x296ThermometerStyle = def{
	name: "grayscale-slow-128x296-thermometer",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 296, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow128x296Thermometer},
}

// buildGrayscaleSlow128x296Thermometer builds the grayscale-slow-128x296-thermometer style with the portraitthermometer layout.
func buildGrayscaleSlow128x296Thermometer(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(snap, pol, ctx, d)
}

var GrayscaleSlow128x296SparkStyle = def{
	name: "grayscale-slow-128x296-spark",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 296, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow128x296Spark},
}

// buildGrayscaleSlow128x296Spark builds the grayscale-slow-128x296-spark style with the portraitspark layout.
func buildGrayscaleSlow128x296Spark(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(snap, pol, ctx, d)
}

var GrayscaleSlow128x296HeatmapStyle = def{
	name: "grayscale-slow-128x296-heatmap",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 296, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow128x296Heatmap},
}

// buildGrayscaleSlow128x296Heatmap builds the grayscale-slow-128x296-heatmap style with the portraitheatmap layout.
func buildGrayscaleSlow128x296Heatmap(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(snap, pol, ctx, d)
}

var GrayscaleSlow128x296LEDsStyle = def{
	name: "grayscale-slow-128x296-leds",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 296, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow128x296Leds},
}

// buildGrayscaleSlow128x296Leds builds the grayscale-slow-128x296-leds style with the portraitleds layout.
func buildGrayscaleSlow128x296Leds(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(snap, pol, ctx, d)
}

var GrayscaleSlow128x296AvgThermoStyle = def{
	name: "grayscale-slow-128x296-avg-thermo",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 296, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow128x296AvgThermo},
}

// buildGrayscaleSlow128x296AvgThermo builds the grayscale-slow-128x296-avg-thermo style with the portraitavgthermo layout.
func buildGrayscaleSlow128x296AvgThermo(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(snap, pol, ctx, d)
}

var GrayscaleSlow128x296MinimalStyle = def{
	name: "grayscale-slow-128x296-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 296, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow128x296Minimal},
}

// buildGrayscaleSlow128x296Minimal builds the grayscale-slow-128x296-minimal style with the minimal layout.
func buildGrayscaleSlow128x296Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var ColorSlow128x296ThermometerStyle = def{
	name: "color-slow-128x296-thermometer",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 296, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow128x296Thermometer},
}

// buildColorSlow128x296Thermometer builds the color-slow-128x296-thermometer style with the portraitthermometer layout.
func buildColorSlow128x296Thermometer(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(snap, pol, ctx, d)
}

var ColorSlow128x296SparkStyle = def{
	name: "color-slow-128x296-spark",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 296, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow128x296Spark},
}

// buildColorSlow128x296Spark builds the color-slow-128x296-spark style with the portraitspark layout.
func buildColorSlow128x296Spark(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(snap, pol, ctx, d)
}

var ColorSlow128x296HeatmapStyle = def{
	name: "color-slow-128x296-heatmap",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 296, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow128x296Heatmap},
}

// buildColorSlow128x296Heatmap builds the color-slow-128x296-heatmap style with the portraitheatmap layout.
func buildColorSlow128x296Heatmap(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(snap, pol, ctx, d)
}

var ColorSlow128x296LEDsStyle = def{
	name: "color-slow-128x296-leds",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 296, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow128x296Leds},
}

// buildColorSlow128x296Leds builds the color-slow-128x296-leds style with the portraitleds layout.
func buildColorSlow128x296Leds(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(snap, pol, ctx, d)
}

var ColorSlow128x296AvgThermoStyle = def{
	name: "color-slow-128x296-avg-thermo",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 296, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow128x296AvgThermo},
}

// buildColorSlow128x296AvgThermo builds the color-slow-128x296-avg-thermo style with the portraitavgthermo layout.
func buildColorSlow128x296AvgThermo(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(snap, pol, ctx, d)
}

var ColorSlow128x296MinimalStyle = def{
	name: "color-slow-128x296-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 296, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow128x296Minimal},
}

// buildColorSlow128x296Minimal builds the color-slow-128x296-minimal style with the minimal layout.
func buildColorSlow128x296Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var GrayscaleSlow128x296CompactStyle = def{
	name: "grayscale-slow-128x296-compact",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 296, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow128x296Compact},
}

// buildGrayscaleSlow128x296Compact builds the grayscale-slow-128x296-compact style with the compact layout.
func buildGrayscaleSlow128x296Compact(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(snap, pol, ctx, d)
}

var ColorSlow128x296CompactStyle = def{
	name: "color-slow-128x296-compact",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 296, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow128x296Compact},
}

// buildColorSlow128x296Compact builds the color-slow-128x296-compact style with the compact layout.
func buildColorSlow128x296Compact(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(snap, pol, ctx, d)
}
