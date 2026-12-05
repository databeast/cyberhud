package styles

import (
	"github.com/databeast/cyberhud/display/modes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
)

// Thermal style declarations for 64x128 panels.

var MonoSlow64x128ThermometerStyle = def{
	name: "mono-slow-64x128-thermometer",
	reqs: style.SurfaceRequirements{MinWidth: 64, MinHeight: 128, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow64x128Thermometer},
}

// buildMonoSlow64x128Thermometer builds the mono-slow-64x128-thermometer style with the portraitthermometer layout.
func buildMonoSlow64x128Thermometer(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(snap, pol, ctx, d)
}

var MonoSlow64x128SparkStyle = def{
	name: "mono-slow-64x128-spark",
	reqs: style.SurfaceRequirements{MinWidth: 64, MinHeight: 128, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow64x128Spark},
}

// buildMonoSlow64x128Spark builds the mono-slow-64x128-spark style with the portraitspark layout.
func buildMonoSlow64x128Spark(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(snap, pol, ctx, d)
}

var MonoSlow64x128HeatmapStyle = def{
	name: "mono-slow-64x128-heatmap",
	reqs: style.SurfaceRequirements{MinWidth: 64, MinHeight: 128, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow64x128Heatmap},
}

// buildMonoSlow64x128Heatmap builds the mono-slow-64x128-heatmap style with the portraitheatmap layout.
func buildMonoSlow64x128Heatmap(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(snap, pol, ctx, d)
}

var MonoSlow64x128LEDsStyle = def{
	name: "mono-slow-64x128-leds",
	reqs: style.SurfaceRequirements{MinWidth: 64, MinHeight: 128, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow64x128Leds},
}

// buildMonoSlow64x128Leds builds the mono-slow-64x128-leds style with the portraitleds layout.
func buildMonoSlow64x128Leds(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(snap, pol, ctx, d)
}

var MonoSlow64x128AvgThermoStyle = def{
	name: "mono-slow-64x128-avg-thermo",
	reqs: style.SurfaceRequirements{MinWidth: 64, MinHeight: 128, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow64x128AvgThermo},
}

// buildMonoSlow64x128AvgThermo builds the mono-slow-64x128-avg-thermo style with the portraitavgthermo layout.
func buildMonoSlow64x128AvgThermo(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(snap, pol, ctx, d)
}

var MonoSlow64x128MinimalStyle = def{
	name: "mono-slow-64x128-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 64, MinHeight: 128, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow64x128Minimal},
}

// buildMonoSlow64x128Minimal builds the mono-slow-64x128-minimal style with the minimal layout.
func buildMonoSlow64x128Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var MonoFast64x128ThermometerStyle = def{
	name: "mono-fast-64x128-thermometer",
	reqs: style.SurfaceRequirements{MinWidth: 64, MinHeight: 128, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast64x128Thermometer},
}

// buildMonoFast64x128Thermometer builds the mono-fast-64x128-thermometer style with the portraitthermometer layout.
func buildMonoFast64x128Thermometer(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(snap, pol, ctx, d)
}

var MonoFast64x128SparkStyle = def{
	name: "mono-fast-64x128-spark",
	reqs: style.SurfaceRequirements{MinWidth: 64, MinHeight: 128, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast64x128Spark},
}

// buildMonoFast64x128Spark builds the mono-fast-64x128-spark style with the portraitspark layout.
func buildMonoFast64x128Spark(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(snap, pol, ctx, d)
}

var MonoFast64x128HeatmapStyle = def{
	name: "mono-fast-64x128-heatmap",
	reqs: style.SurfaceRequirements{MinWidth: 64, MinHeight: 128, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast64x128Heatmap},
}

// buildMonoFast64x128Heatmap builds the mono-fast-64x128-heatmap style with the portraitheatmap layout.
func buildMonoFast64x128Heatmap(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(snap, pol, ctx, d)
}

var MonoFast64x128LEDsStyle = def{
	name: "mono-fast-64x128-leds",
	reqs: style.SurfaceRequirements{MinWidth: 64, MinHeight: 128, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast64x128Leds},
}

// buildMonoFast64x128Leds builds the mono-fast-64x128-leds style with the portraitleds layout.
func buildMonoFast64x128Leds(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(snap, pol, ctx, d)
}

var MonoFast64x128AvgThermoStyle = def{
	name: "mono-fast-64x128-avg-thermo",
	reqs: style.SurfaceRequirements{MinWidth: 64, MinHeight: 128, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast64x128AvgThermo},
}

// buildMonoFast64x128AvgThermo builds the mono-fast-64x128-avg-thermo style with the portraitavgthermo layout.
func buildMonoFast64x128AvgThermo(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(snap, pol, ctx, d)
}

var MonoFast64x128MinimalStyle = def{
	name: "mono-fast-64x128-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 64, MinHeight: 128, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast64x128Minimal},
}

// buildMonoFast64x128Minimal builds the mono-fast-64x128-minimal style with the minimal layout.
func buildMonoFast64x128Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var GrayscaleSlow64x128ThermometerStyle = def{
	name: "grayscale-slow-64x128-thermometer",
	reqs: style.SurfaceRequirements{MinWidth: 64, MinHeight: 128, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow64x128Thermometer},
}

// buildGrayscaleSlow64x128Thermometer builds the grayscale-slow-64x128-thermometer style with the portraitthermometer layout.
func buildGrayscaleSlow64x128Thermometer(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(snap, pol, ctx, d)
}

var GrayscaleSlow64x128SparkStyle = def{
	name: "grayscale-slow-64x128-spark",
	reqs: style.SurfaceRequirements{MinWidth: 64, MinHeight: 128, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow64x128Spark},
}

// buildGrayscaleSlow64x128Spark builds the grayscale-slow-64x128-spark style with the portraitspark layout.
func buildGrayscaleSlow64x128Spark(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(snap, pol, ctx, d)
}

var GrayscaleSlow64x128HeatmapStyle = def{
	name: "grayscale-slow-64x128-heatmap",
	reqs: style.SurfaceRequirements{MinWidth: 64, MinHeight: 128, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow64x128Heatmap},
}

// buildGrayscaleSlow64x128Heatmap builds the grayscale-slow-64x128-heatmap style with the portraitheatmap layout.
func buildGrayscaleSlow64x128Heatmap(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(snap, pol, ctx, d)
}

var GrayscaleSlow64x128LEDsStyle = def{
	name: "grayscale-slow-64x128-leds",
	reqs: style.SurfaceRequirements{MinWidth: 64, MinHeight: 128, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow64x128Leds},
}

// buildGrayscaleSlow64x128Leds builds the grayscale-slow-64x128-leds style with the portraitleds layout.
func buildGrayscaleSlow64x128Leds(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(snap, pol, ctx, d)
}

var GrayscaleSlow64x128AvgThermoStyle = def{
	name: "grayscale-slow-64x128-avg-thermo",
	reqs: style.SurfaceRequirements{MinWidth: 64, MinHeight: 128, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow64x128AvgThermo},
}

// buildGrayscaleSlow64x128AvgThermo builds the grayscale-slow-64x128-avg-thermo style with the portraitavgthermo layout.
func buildGrayscaleSlow64x128AvgThermo(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(snap, pol, ctx, d)
}

var GrayscaleSlow64x128MinimalStyle = def{
	name: "grayscale-slow-64x128-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 64, MinHeight: 128, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow64x128Minimal},
}

// buildGrayscaleSlow64x128Minimal builds the grayscale-slow-64x128-minimal style with the minimal layout.
func buildGrayscaleSlow64x128Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var ColorSlow64x128ThermometerStyle = def{
	name: "color-slow-64x128-thermometer",
	reqs: style.SurfaceRequirements{MinWidth: 64, MinHeight: 128, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow64x128Thermometer},
}

// buildColorSlow64x128Thermometer builds the color-slow-64x128-thermometer style with the portraitthermometer layout.
func buildColorSlow64x128Thermometer(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(snap, pol, ctx, d)
}

var ColorSlow64x128SparkStyle = def{
	name: "color-slow-64x128-spark",
	reqs: style.SurfaceRequirements{MinWidth: 64, MinHeight: 128, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow64x128Spark},
}

// buildColorSlow64x128Spark builds the color-slow-64x128-spark style with the portraitspark layout.
func buildColorSlow64x128Spark(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(snap, pol, ctx, d)
}

var ColorSlow64x128HeatmapStyle = def{
	name: "color-slow-64x128-heatmap",
	reqs: style.SurfaceRequirements{MinWidth: 64, MinHeight: 128, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow64x128Heatmap},
}

// buildColorSlow64x128Heatmap builds the color-slow-64x128-heatmap style with the portraitheatmap layout.
func buildColorSlow64x128Heatmap(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(snap, pol, ctx, d)
}

var ColorSlow64x128LEDsStyle = def{
	name: "color-slow-64x128-leds",
	reqs: style.SurfaceRequirements{MinWidth: 64, MinHeight: 128, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow64x128Leds},
}

// buildColorSlow64x128Leds builds the color-slow-64x128-leds style with the portraitleds layout.
func buildColorSlow64x128Leds(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(snap, pol, ctx, d)
}

var ColorSlow64x128AvgThermoStyle = def{
	name: "color-slow-64x128-avg-thermo",
	reqs: style.SurfaceRequirements{MinWidth: 64, MinHeight: 128, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow64x128AvgThermo},
}

// buildColorSlow64x128AvgThermo builds the color-slow-64x128-avg-thermo style with the portraitavgthermo layout.
func buildColorSlow64x128AvgThermo(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(snap, pol, ctx, d)
}

var ColorSlow64x128MinimalStyle = def{
	name: "color-slow-64x128-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 64, MinHeight: 128, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow64x128Minimal},
}

// buildColorSlow64x128Minimal builds the color-slow-64x128-minimal style with the minimal layout.
func buildColorSlow64x128Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}
