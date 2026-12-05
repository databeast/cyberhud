package styles

import (
	"github.com/databeast/cyberhud/display/modes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
)

// Thermal style declarations for 480x800 panels.

var GrayscaleSlow480x800ThermometerStyle = def{
	name: "grayscale-slow-480x800-thermometer",
	reqs: style.SurfaceRequirements{MinWidth: 480, MinHeight: 800, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow480x800Thermometer},
}

// buildGrayscaleSlow480x800Thermometer builds the grayscale-slow-480x800-thermometer style with the portraitthermometer layout.
func buildGrayscaleSlow480x800Thermometer(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(snap, pol, ctx, d)
}

var GrayscaleSlow480x800SparkStyle = def{
	name: "grayscale-slow-480x800-spark",
	reqs: style.SurfaceRequirements{MinWidth: 480, MinHeight: 800, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow480x800Spark},
}

// buildGrayscaleSlow480x800Spark builds the grayscale-slow-480x800-spark style with the portraitspark layout.
func buildGrayscaleSlow480x800Spark(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(snap, pol, ctx, d)
}

var GrayscaleSlow480x800HeatmapStyle = def{
	name: "grayscale-slow-480x800-heatmap",
	reqs: style.SurfaceRequirements{MinWidth: 480, MinHeight: 800, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow480x800Heatmap},
}

// buildGrayscaleSlow480x800Heatmap builds the grayscale-slow-480x800-heatmap style with the portraitheatmap layout.
func buildGrayscaleSlow480x800Heatmap(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(snap, pol, ctx, d)
}

var GrayscaleSlow480x800LEDsStyle = def{
	name: "grayscale-slow-480x800-leds",
	reqs: style.SurfaceRequirements{MinWidth: 480, MinHeight: 800, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow480x800Leds},
}

// buildGrayscaleSlow480x800Leds builds the grayscale-slow-480x800-leds style with the portraitleds layout.
func buildGrayscaleSlow480x800Leds(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(snap, pol, ctx, d)
}

var GrayscaleSlow480x800AvgThermoStyle = def{
	name: "grayscale-slow-480x800-avg-thermo",
	reqs: style.SurfaceRequirements{MinWidth: 480, MinHeight: 800, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow480x800AvgThermo},
}

// buildGrayscaleSlow480x800AvgThermo builds the grayscale-slow-480x800-avg-thermo style with the portraitavgthermo layout.
func buildGrayscaleSlow480x800AvgThermo(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(snap, pol, ctx, d)
}

var GrayscaleSlow480x800MinimalStyle = def{
	name: "grayscale-slow-480x800-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 480, MinHeight: 800, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow480x800Minimal},
}

// buildGrayscaleSlow480x800Minimal builds the grayscale-slow-480x800-minimal style with the minimal layout.
func buildGrayscaleSlow480x800Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var GrayscaleFast480x800ThermometerStyle = def{
	name: "grayscale-fast-480x800-thermometer",
	reqs: style.SurfaceRequirements{MinWidth: 480, MinHeight: 800, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast480x800Thermometer},
}

// buildGrayscaleFast480x800Thermometer builds the grayscale-fast-480x800-thermometer style with the portraitthermometer layout.
func buildGrayscaleFast480x800Thermometer(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(snap, pol, ctx, d)
}

var GrayscaleFast480x800SparkStyle = def{
	name: "grayscale-fast-480x800-spark",
	reqs: style.SurfaceRequirements{MinWidth: 480, MinHeight: 800, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast480x800Spark},
}

// buildGrayscaleFast480x800Spark builds the grayscale-fast-480x800-spark style with the portraitspark layout.
func buildGrayscaleFast480x800Spark(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(snap, pol, ctx, d)
}

var GrayscaleFast480x800HeatmapStyle = def{
	name: "grayscale-fast-480x800-heatmap",
	reqs: style.SurfaceRequirements{MinWidth: 480, MinHeight: 800, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast480x800Heatmap},
}

// buildGrayscaleFast480x800Heatmap builds the grayscale-fast-480x800-heatmap style with the portraitheatmap layout.
func buildGrayscaleFast480x800Heatmap(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(snap, pol, ctx, d)
}

var GrayscaleFast480x800LEDsStyle = def{
	name: "grayscale-fast-480x800-leds",
	reqs: style.SurfaceRequirements{MinWidth: 480, MinHeight: 800, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast480x800Leds},
}

// buildGrayscaleFast480x800Leds builds the grayscale-fast-480x800-leds style with the portraitleds layout.
func buildGrayscaleFast480x800Leds(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(snap, pol, ctx, d)
}

var GrayscaleFast480x800AvgThermoStyle = def{
	name: "grayscale-fast-480x800-avg-thermo",
	reqs: style.SurfaceRequirements{MinWidth: 480, MinHeight: 800, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast480x800AvgThermo},
}

// buildGrayscaleFast480x800AvgThermo builds the grayscale-fast-480x800-avg-thermo style with the portraitavgthermo layout.
func buildGrayscaleFast480x800AvgThermo(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(snap, pol, ctx, d)
}

var GrayscaleFast480x800MinimalStyle = def{
	name: "grayscale-fast-480x800-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 480, MinHeight: 800, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast480x800Minimal},
}

// buildGrayscaleFast480x800Minimal builds the grayscale-fast-480x800-minimal style with the minimal layout.
func buildGrayscaleFast480x800Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var ColorSlow480x800ThermometerStyle = def{
	name: "color-slow-480x800-thermometer",
	reqs: style.SurfaceRequirements{MinWidth: 480, MinHeight: 800, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow480x800Thermometer},
}

// buildColorSlow480x800Thermometer builds the color-slow-480x800-thermometer style with the portraitthermometer layout.
func buildColorSlow480x800Thermometer(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(snap, pol, ctx, d)
}

var ColorSlow480x800SparkStyle = def{
	name: "color-slow-480x800-spark",
	reqs: style.SurfaceRequirements{MinWidth: 480, MinHeight: 800, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow480x800Spark},
}

// buildColorSlow480x800Spark builds the color-slow-480x800-spark style with the portraitspark layout.
func buildColorSlow480x800Spark(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(snap, pol, ctx, d)
}

var ColorSlow480x800HeatmapStyle = def{
	name: "color-slow-480x800-heatmap",
	reqs: style.SurfaceRequirements{MinWidth: 480, MinHeight: 800, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow480x800Heatmap},
}

// buildColorSlow480x800Heatmap builds the color-slow-480x800-heatmap style with the portraitheatmap layout.
func buildColorSlow480x800Heatmap(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(snap, pol, ctx, d)
}

var ColorSlow480x800LEDsStyle = def{
	name: "color-slow-480x800-leds",
	reqs: style.SurfaceRequirements{MinWidth: 480, MinHeight: 800, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow480x800Leds},
}

// buildColorSlow480x800Leds builds the color-slow-480x800-leds style with the portraitleds layout.
func buildColorSlow480x800Leds(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(snap, pol, ctx, d)
}

var ColorSlow480x800AvgThermoStyle = def{
	name: "color-slow-480x800-avg-thermo",
	reqs: style.SurfaceRequirements{MinWidth: 480, MinHeight: 800, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow480x800AvgThermo},
}

// buildColorSlow480x800AvgThermo builds the color-slow-480x800-avg-thermo style with the portraitavgthermo layout.
func buildColorSlow480x800AvgThermo(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(snap, pol, ctx, d)
}

var ColorSlow480x800MinimalStyle = def{
	name: "color-slow-480x800-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 480, MinHeight: 800, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow480x800Minimal},
}

// buildColorSlow480x800Minimal builds the color-slow-480x800-minimal style with the minimal layout.
func buildColorSlow480x800Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var ColorFast480x800ThermometerStyle = def{
	name: "color-fast-480x800-thermometer",
	reqs: style.SurfaceRequirements{MinWidth: 480, MinHeight: 800, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast480x800Thermometer},
}

// buildColorFast480x800Thermometer builds the color-fast-480x800-thermometer style with the portraitthermometer layout.
func buildColorFast480x800Thermometer(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(snap, pol, ctx, d)
}

var ColorFast480x800SparkStyle = def{
	name: "color-fast-480x800-spark",
	reqs: style.SurfaceRequirements{MinWidth: 480, MinHeight: 800, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast480x800Spark},
}

// buildColorFast480x800Spark builds the color-fast-480x800-spark style with the portraitspark layout.
func buildColorFast480x800Spark(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(snap, pol, ctx, d)
}

var ColorFast480x800HeatmapStyle = def{
	name: "color-fast-480x800-heatmap",
	reqs: style.SurfaceRequirements{MinWidth: 480, MinHeight: 800, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast480x800Heatmap},
}

// buildColorFast480x800Heatmap builds the color-fast-480x800-heatmap style with the portraitheatmap layout.
func buildColorFast480x800Heatmap(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(snap, pol, ctx, d)
}

var ColorFast480x800LEDsStyle = def{
	name: "color-fast-480x800-leds",
	reqs: style.SurfaceRequirements{MinWidth: 480, MinHeight: 800, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast480x800Leds},
}

// buildColorFast480x800Leds builds the color-fast-480x800-leds style with the portraitleds layout.
func buildColorFast480x800Leds(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(snap, pol, ctx, d)
}

var ColorFast480x800AvgThermoStyle = def{
	name: "color-fast-480x800-avg-thermo",
	reqs: style.SurfaceRequirements{MinWidth: 480, MinHeight: 800, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast480x800AvgThermo},
}

// buildColorFast480x800AvgThermo builds the color-fast-480x800-avg-thermo style with the portraitavgthermo layout.
func buildColorFast480x800AvgThermo(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(snap, pol, ctx, d)
}

var ColorFast480x800MinimalStyle = def{
	name: "color-fast-480x800-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 480, MinHeight: 800, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast480x800Minimal},
}

// buildColorFast480x800Minimal builds the color-fast-480x800-minimal style with the minimal layout.
func buildColorFast480x800Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}
