package styles

import (
	"github.com/databeast/cyberhud/display/modes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
)

// Thermal style declarations for 135x240 panels.

var MonoSlow135x240ThermometerStyle = def{
	name: "mono-slow-135x240-thermometer",
	reqs: style.SurfaceRequirements{MinWidth: 135, MinHeight: 240, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow135x240Thermometer},
}

// buildMonoSlow135x240Thermometer builds the mono-slow-135x240-thermometer style with the portraitthermometer layout.
func buildMonoSlow135x240Thermometer(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(snap, pol, ctx, d)
}

var MonoSlow135x240SparkStyle = def{
	name: "mono-slow-135x240-spark",
	reqs: style.SurfaceRequirements{MinWidth: 135, MinHeight: 240, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow135x240Spark},
}

// buildMonoSlow135x240Spark builds the mono-slow-135x240-spark style with the portraitspark layout.
func buildMonoSlow135x240Spark(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(snap, pol, ctx, d)
}

var MonoSlow135x240HeatmapStyle = def{
	name: "mono-slow-135x240-heatmap",
	reqs: style.SurfaceRequirements{MinWidth: 135, MinHeight: 240, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow135x240Heatmap},
}

// buildMonoSlow135x240Heatmap builds the mono-slow-135x240-heatmap style with the portraitheatmap layout.
func buildMonoSlow135x240Heatmap(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(snap, pol, ctx, d)
}

var MonoSlow135x240LEDsStyle = def{
	name: "mono-slow-135x240-leds",
	reqs: style.SurfaceRequirements{MinWidth: 135, MinHeight: 240, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow135x240Leds},
}

// buildMonoSlow135x240Leds builds the mono-slow-135x240-leds style with the portraitleds layout.
func buildMonoSlow135x240Leds(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(snap, pol, ctx, d)
}

var MonoSlow135x240AvgThermoStyle = def{
	name: "mono-slow-135x240-avg-thermo",
	reqs: style.SurfaceRequirements{MinWidth: 135, MinHeight: 240, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow135x240AvgThermo},
}

// buildMonoSlow135x240AvgThermo builds the mono-slow-135x240-avg-thermo style with the portraitavgthermo layout.
func buildMonoSlow135x240AvgThermo(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(snap, pol, ctx, d)
}

var MonoSlow135x240MinimalStyle = def{
	name: "mono-slow-135x240-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 135, MinHeight: 240, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow135x240Minimal},
}

// buildMonoSlow135x240Minimal builds the mono-slow-135x240-minimal style with the minimal layout.
func buildMonoSlow135x240Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var GrayscaleSlow135x240ThermometerStyle = def{
	name: "grayscale-slow-135x240-thermometer",
	reqs: style.SurfaceRequirements{MinWidth: 135, MinHeight: 240, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow135x240Thermometer},
}

// buildGrayscaleSlow135x240Thermometer builds the grayscale-slow-135x240-thermometer style with the portraitthermometer layout.
func buildGrayscaleSlow135x240Thermometer(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(snap, pol, ctx, d)
}

var GrayscaleSlow135x240SparkStyle = def{
	name: "grayscale-slow-135x240-spark",
	reqs: style.SurfaceRequirements{MinWidth: 135, MinHeight: 240, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow135x240Spark},
}

// buildGrayscaleSlow135x240Spark builds the grayscale-slow-135x240-spark style with the portraitspark layout.
func buildGrayscaleSlow135x240Spark(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(snap, pol, ctx, d)
}

var GrayscaleSlow135x240HeatmapStyle = def{
	name: "grayscale-slow-135x240-heatmap",
	reqs: style.SurfaceRequirements{MinWidth: 135, MinHeight: 240, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow135x240Heatmap},
}

// buildGrayscaleSlow135x240Heatmap builds the grayscale-slow-135x240-heatmap style with the portraitheatmap layout.
func buildGrayscaleSlow135x240Heatmap(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(snap, pol, ctx, d)
}

var GrayscaleSlow135x240LEDsStyle = def{
	name: "grayscale-slow-135x240-leds",
	reqs: style.SurfaceRequirements{MinWidth: 135, MinHeight: 240, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow135x240Leds},
}

// buildGrayscaleSlow135x240Leds builds the grayscale-slow-135x240-leds style with the portraitleds layout.
func buildGrayscaleSlow135x240Leds(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(snap, pol, ctx, d)
}

var GrayscaleSlow135x240AvgThermoStyle = def{
	name: "grayscale-slow-135x240-avg-thermo",
	reqs: style.SurfaceRequirements{MinWidth: 135, MinHeight: 240, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow135x240AvgThermo},
}

// buildGrayscaleSlow135x240AvgThermo builds the grayscale-slow-135x240-avg-thermo style with the portraitavgthermo layout.
func buildGrayscaleSlow135x240AvgThermo(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(snap, pol, ctx, d)
}

var GrayscaleSlow135x240MinimalStyle = def{
	name: "grayscale-slow-135x240-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 135, MinHeight: 240, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow135x240Minimal},
}

// buildGrayscaleSlow135x240Minimal builds the grayscale-slow-135x240-minimal style with the minimal layout.
func buildGrayscaleSlow135x240Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var GrayscaleFast135x240ThermometerStyle = def{
	name: "grayscale-fast-135x240-thermometer",
	reqs: style.SurfaceRequirements{MinWidth: 135, MinHeight: 240, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast135x240Thermometer},
}

// buildGrayscaleFast135x240Thermometer builds the grayscale-fast-135x240-thermometer style with the portraitthermometer layout.
func buildGrayscaleFast135x240Thermometer(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(snap, pol, ctx, d)
}

var GrayscaleFast135x240SparkStyle = def{
	name: "grayscale-fast-135x240-spark",
	reqs: style.SurfaceRequirements{MinWidth: 135, MinHeight: 240, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast135x240Spark},
}

// buildGrayscaleFast135x240Spark builds the grayscale-fast-135x240-spark style with the portraitspark layout.
func buildGrayscaleFast135x240Spark(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(snap, pol, ctx, d)
}

var GrayscaleFast135x240HeatmapStyle = def{
	name: "grayscale-fast-135x240-heatmap",
	reqs: style.SurfaceRequirements{MinWidth: 135, MinHeight: 240, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast135x240Heatmap},
}

// buildGrayscaleFast135x240Heatmap builds the grayscale-fast-135x240-heatmap style with the portraitheatmap layout.
func buildGrayscaleFast135x240Heatmap(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(snap, pol, ctx, d)
}

var GrayscaleFast135x240LEDsStyle = def{
	name: "grayscale-fast-135x240-leds",
	reqs: style.SurfaceRequirements{MinWidth: 135, MinHeight: 240, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast135x240Leds},
}

// buildGrayscaleFast135x240Leds builds the grayscale-fast-135x240-leds style with the portraitleds layout.
func buildGrayscaleFast135x240Leds(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(snap, pol, ctx, d)
}

var GrayscaleFast135x240AvgThermoStyle = def{
	name: "grayscale-fast-135x240-avg-thermo",
	reqs: style.SurfaceRequirements{MinWidth: 135, MinHeight: 240, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast135x240AvgThermo},
}

// buildGrayscaleFast135x240AvgThermo builds the grayscale-fast-135x240-avg-thermo style with the portraitavgthermo layout.
func buildGrayscaleFast135x240AvgThermo(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(snap, pol, ctx, d)
}

var GrayscaleFast135x240MinimalStyle = def{
	name: "grayscale-fast-135x240-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 135, MinHeight: 240, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast135x240Minimal},
}

// buildGrayscaleFast135x240Minimal builds the grayscale-fast-135x240-minimal style with the minimal layout.
func buildGrayscaleFast135x240Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var ColorSlow135x240ThermometerStyle = def{
	name: "color-slow-135x240-thermometer",
	reqs: style.SurfaceRequirements{MinWidth: 135, MinHeight: 240, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow135x240Thermometer},
}

// buildColorSlow135x240Thermometer builds the color-slow-135x240-thermometer style with the portraitthermometer layout.
func buildColorSlow135x240Thermometer(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(snap, pol, ctx, d)
}

var ColorSlow135x240SparkStyle = def{
	name: "color-slow-135x240-spark",
	reqs: style.SurfaceRequirements{MinWidth: 135, MinHeight: 240, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow135x240Spark},
}

// buildColorSlow135x240Spark builds the color-slow-135x240-spark style with the portraitspark layout.
func buildColorSlow135x240Spark(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(snap, pol, ctx, d)
}

var ColorSlow135x240HeatmapStyle = def{
	name: "color-slow-135x240-heatmap",
	reqs: style.SurfaceRequirements{MinWidth: 135, MinHeight: 240, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow135x240Heatmap},
}

// buildColorSlow135x240Heatmap builds the color-slow-135x240-heatmap style with the portraitheatmap layout.
func buildColorSlow135x240Heatmap(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(snap, pol, ctx, d)
}

var ColorSlow135x240LEDsStyle = def{
	name: "color-slow-135x240-leds",
	reqs: style.SurfaceRequirements{MinWidth: 135, MinHeight: 240, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow135x240Leds},
}

// buildColorSlow135x240Leds builds the color-slow-135x240-leds style with the portraitleds layout.
func buildColorSlow135x240Leds(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(snap, pol, ctx, d)
}

var ColorSlow135x240AvgThermoStyle = def{
	name: "color-slow-135x240-avg-thermo",
	reqs: style.SurfaceRequirements{MinWidth: 135, MinHeight: 240, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow135x240AvgThermo},
}

// buildColorSlow135x240AvgThermo builds the color-slow-135x240-avg-thermo style with the portraitavgthermo layout.
func buildColorSlow135x240AvgThermo(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(snap, pol, ctx, d)
}

var ColorSlow135x240MinimalStyle = def{
	name: "color-slow-135x240-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 135, MinHeight: 240, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow135x240Minimal},
}

// buildColorSlow135x240Minimal builds the color-slow-135x240-minimal style with the minimal layout.
func buildColorSlow135x240Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var ColorFast135x240ThermometerStyle = def{
	name: "color-fast-135x240-thermometer",
	reqs: style.SurfaceRequirements{MinWidth: 135, MinHeight: 240, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast135x240Thermometer},
}

// buildColorFast135x240Thermometer builds the color-fast-135x240-thermometer style with the portraitthermometer layout.
func buildColorFast135x240Thermometer(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(snap, pol, ctx, d)
}

var ColorFast135x240SparkStyle = def{
	name: "color-fast-135x240-spark",
	reqs: style.SurfaceRequirements{MinWidth: 135, MinHeight: 240, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast135x240Spark},
}

// buildColorFast135x240Spark builds the color-fast-135x240-spark style with the portraitspark layout.
func buildColorFast135x240Spark(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(snap, pol, ctx, d)
}

var ColorFast135x240HeatmapStyle = def{
	name: "color-fast-135x240-heatmap",
	reqs: style.SurfaceRequirements{MinWidth: 135, MinHeight: 240, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast135x240Heatmap},
}

// buildColorFast135x240Heatmap builds the color-fast-135x240-heatmap style with the portraitheatmap layout.
func buildColorFast135x240Heatmap(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(snap, pol, ctx, d)
}

var ColorFast135x240LEDsStyle = def{
	name: "color-fast-135x240-leds",
	reqs: style.SurfaceRequirements{MinWidth: 135, MinHeight: 240, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast135x240Leds},
}

// buildColorFast135x240Leds builds the color-fast-135x240-leds style with the portraitleds layout.
func buildColorFast135x240Leds(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(snap, pol, ctx, d)
}

var ColorFast135x240AvgThermoStyle = def{
	name: "color-fast-135x240-avg-thermo",
	reqs: style.SurfaceRequirements{MinWidth: 135, MinHeight: 240, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast135x240AvgThermo},
}

// buildColorFast135x240AvgThermo builds the color-fast-135x240-avg-thermo style with the portraitavgthermo layout.
func buildColorFast135x240AvgThermo(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(snap, pol, ctx, d)
}

var ColorFast135x240MinimalStyle = def{
	name: "color-fast-135x240-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 135, MinHeight: 240, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast135x240Minimal},
}

// buildColorFast135x240Minimal builds the color-fast-135x240-minimal style with the minimal layout.
func buildColorFast135x240Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var MonoSlow135x240CompactStyle = def{
	name: "mono-slow-135x240-compact",
	reqs: style.SurfaceRequirements{MinWidth: 135, MinHeight: 240, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow135x240Compact},
}

// buildMonoSlow135x240Compact builds the mono-slow-135x240-compact style with the compact layout.
func buildMonoSlow135x240Compact(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(snap, pol, ctx, d)
}

var GrayscaleSlow135x240CompactStyle = def{
	name: "grayscale-slow-135x240-compact",
	reqs: style.SurfaceRequirements{MinWidth: 135, MinHeight: 240, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow135x240Compact},
}

// buildGrayscaleSlow135x240Compact builds the grayscale-slow-135x240-compact style with the compact layout.
func buildGrayscaleSlow135x240Compact(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(snap, pol, ctx, d)
}

var GrayscaleFast135x240CompactStyle = def{
	name: "grayscale-fast-135x240-compact",
	reqs: style.SurfaceRequirements{MinWidth: 135, MinHeight: 240, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast135x240Compact},
}

// buildGrayscaleFast135x240Compact builds the grayscale-fast-135x240-compact style with the compact layout.
func buildGrayscaleFast135x240Compact(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(snap, pol, ctx, d)
}

var ColorSlow135x240CompactStyle = def{
	name: "color-slow-135x240-compact",
	reqs: style.SurfaceRequirements{MinWidth: 135, MinHeight: 240, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow135x240Compact},
}

// buildColorSlow135x240Compact builds the color-slow-135x240-compact style with the compact layout.
func buildColorSlow135x240Compact(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(snap, pol, ctx, d)
}

var ColorFast135x240CompactStyle = def{
	name: "color-fast-135x240-compact",
	reqs: style.SurfaceRequirements{MinWidth: 135, MinHeight: 240, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast135x240Compact},
}

// buildColorFast135x240Compact builds the color-fast-135x240-compact style with the compact layout.
func buildColorFast135x240Compact(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(snap, pol, ctx, d)
}
