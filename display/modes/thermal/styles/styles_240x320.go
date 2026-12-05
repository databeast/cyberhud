package styles

import (
	"github.com/databeast/cyberhud/display/modes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
)

// Thermal style declarations for 240x320 panels.

var MonoSlow240x320ThermometerStyle = def{
	name: "mono-slow-240x320-thermometer",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 320, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow240x320Thermometer},
}

// buildMonoSlow240x320Thermometer builds the mono-slow-240x320-thermometer style with the portraitthermometer layout.
func buildMonoSlow240x320Thermometer(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(snap, pol, ctx, d)
}

var MonoSlow240x320SparkStyle = def{
	name: "mono-slow-240x320-spark",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 320, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow240x320Spark},
}

// buildMonoSlow240x320Spark builds the mono-slow-240x320-spark style with the portraitspark layout.
func buildMonoSlow240x320Spark(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(snap, pol, ctx, d)
}

var MonoSlow240x320HeatmapStyle = def{
	name: "mono-slow-240x320-heatmap",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 320, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow240x320Heatmap},
}

// buildMonoSlow240x320Heatmap builds the mono-slow-240x320-heatmap style with the portraitheatmap layout.
func buildMonoSlow240x320Heatmap(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(snap, pol, ctx, d)
}

var MonoSlow240x320LEDsStyle = def{
	name: "mono-slow-240x320-leds",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 320, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow240x320Leds},
}

// buildMonoSlow240x320Leds builds the mono-slow-240x320-leds style with the portraitleds layout.
func buildMonoSlow240x320Leds(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(snap, pol, ctx, d)
}

var MonoSlow240x320AvgThermoStyle = def{
	name: "mono-slow-240x320-avg-thermo",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 320, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow240x320AvgThermo},
}

// buildMonoSlow240x320AvgThermo builds the mono-slow-240x320-avg-thermo style with the portraitavgthermo layout.
func buildMonoSlow240x320AvgThermo(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(snap, pol, ctx, d)
}

var MonoSlow240x320MinimalStyle = def{
	name: "mono-slow-240x320-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 320, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow240x320Minimal},
}

// buildMonoSlow240x320Minimal builds the mono-slow-240x320-minimal style with the minimal layout.
func buildMonoSlow240x320Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var GrayscaleSlow240x320ThermometerStyle = def{
	name: "grayscale-slow-240x320-thermometer",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 320, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow240x320Thermometer},
}

// buildGrayscaleSlow240x320Thermometer builds the grayscale-slow-240x320-thermometer style with the portraitthermometer layout.
func buildGrayscaleSlow240x320Thermometer(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(snap, pol, ctx, d)
}

var GrayscaleSlow240x320SparkStyle = def{
	name: "grayscale-slow-240x320-spark",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 320, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow240x320Spark},
}

// buildGrayscaleSlow240x320Spark builds the grayscale-slow-240x320-spark style with the portraitspark layout.
func buildGrayscaleSlow240x320Spark(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(snap, pol, ctx, d)
}

var GrayscaleSlow240x320HeatmapStyle = def{
	name: "grayscale-slow-240x320-heatmap",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 320, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow240x320Heatmap},
}

// buildGrayscaleSlow240x320Heatmap builds the grayscale-slow-240x320-heatmap style with the portraitheatmap layout.
func buildGrayscaleSlow240x320Heatmap(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(snap, pol, ctx, d)
}

var GrayscaleSlow240x320LEDsStyle = def{
	name: "grayscale-slow-240x320-leds",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 320, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow240x320Leds},
}

// buildGrayscaleSlow240x320Leds builds the grayscale-slow-240x320-leds style with the portraitleds layout.
func buildGrayscaleSlow240x320Leds(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(snap, pol, ctx, d)
}

var GrayscaleSlow240x320AvgThermoStyle = def{
	name: "grayscale-slow-240x320-avg-thermo",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 320, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow240x320AvgThermo},
}

// buildGrayscaleSlow240x320AvgThermo builds the grayscale-slow-240x320-avg-thermo style with the portraitavgthermo layout.
func buildGrayscaleSlow240x320AvgThermo(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(snap, pol, ctx, d)
}

var GrayscaleSlow240x320MinimalStyle = def{
	name: "grayscale-slow-240x320-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 320, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow240x320Minimal},
}

// buildGrayscaleSlow240x320Minimal builds the grayscale-slow-240x320-minimal style with the minimal layout.
func buildGrayscaleSlow240x320Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var GrayscaleFast240x320ThermometerStyle = def{
	name: "grayscale-fast-240x320-thermometer",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 320, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast240x320Thermometer},
}

// buildGrayscaleFast240x320Thermometer builds the grayscale-fast-240x320-thermometer style with the portraitthermometer layout.
func buildGrayscaleFast240x320Thermometer(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(snap, pol, ctx, d)
}

var GrayscaleFast240x320SparkStyle = def{
	name: "grayscale-fast-240x320-spark",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 320, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast240x320Spark},
}

// buildGrayscaleFast240x320Spark builds the grayscale-fast-240x320-spark style with the portraitspark layout.
func buildGrayscaleFast240x320Spark(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(snap, pol, ctx, d)
}

var GrayscaleFast240x320HeatmapStyle = def{
	name: "grayscale-fast-240x320-heatmap",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 320, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast240x320Heatmap},
}

// buildGrayscaleFast240x320Heatmap builds the grayscale-fast-240x320-heatmap style with the portraitheatmap layout.
func buildGrayscaleFast240x320Heatmap(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(snap, pol, ctx, d)
}

var GrayscaleFast240x320LEDsStyle = def{
	name: "grayscale-fast-240x320-leds",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 320, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast240x320Leds},
}

// buildGrayscaleFast240x320Leds builds the grayscale-fast-240x320-leds style with the portraitleds layout.
func buildGrayscaleFast240x320Leds(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(snap, pol, ctx, d)
}

var GrayscaleFast240x320AvgThermoStyle = def{
	name: "grayscale-fast-240x320-avg-thermo",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 320, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast240x320AvgThermo},
}

// buildGrayscaleFast240x320AvgThermo builds the grayscale-fast-240x320-avg-thermo style with the portraitavgthermo layout.
func buildGrayscaleFast240x320AvgThermo(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(snap, pol, ctx, d)
}

var GrayscaleFast240x320MinimalStyle = def{
	name: "grayscale-fast-240x320-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 320, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast240x320Minimal},
}

// buildGrayscaleFast240x320Minimal builds the grayscale-fast-240x320-minimal style with the minimal layout.
func buildGrayscaleFast240x320Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var ColorSlow240x320ThermometerStyle = def{
	name: "color-slow-240x320-thermometer",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 320, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow240x320Thermometer},
}

// buildColorSlow240x320Thermometer builds the color-slow-240x320-thermometer style with the portraitthermometer layout.
func buildColorSlow240x320Thermometer(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(snap, pol, ctx, d)
}

var ColorSlow240x320SparkStyle = def{
	name: "color-slow-240x320-spark",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 320, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow240x320Spark},
}

// buildColorSlow240x320Spark builds the color-slow-240x320-spark style with the portraitspark layout.
func buildColorSlow240x320Spark(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(snap, pol, ctx, d)
}

var ColorSlow240x320HeatmapStyle = def{
	name: "color-slow-240x320-heatmap",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 320, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow240x320Heatmap},
}

// buildColorSlow240x320Heatmap builds the color-slow-240x320-heatmap style with the portraitheatmap layout.
func buildColorSlow240x320Heatmap(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(snap, pol, ctx, d)
}

var ColorSlow240x320LEDsStyle = def{
	name: "color-slow-240x320-leds",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 320, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow240x320Leds},
}

// buildColorSlow240x320Leds builds the color-slow-240x320-leds style with the portraitleds layout.
func buildColorSlow240x320Leds(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(snap, pol, ctx, d)
}

var ColorSlow240x320AvgThermoStyle = def{
	name: "color-slow-240x320-avg-thermo",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 320, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow240x320AvgThermo},
}

// buildColorSlow240x320AvgThermo builds the color-slow-240x320-avg-thermo style with the portraitavgthermo layout.
func buildColorSlow240x320AvgThermo(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(snap, pol, ctx, d)
}

var ColorSlow240x320MinimalStyle = def{
	name: "color-slow-240x320-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 320, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow240x320Minimal},
}

// buildColorSlow240x320Minimal builds the color-slow-240x320-minimal style with the minimal layout.
func buildColorSlow240x320Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var ColorFast240x320ThermometerStyle = def{
	name: "color-fast-240x320-thermometer",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 320, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast240x320Thermometer},
}

// buildColorFast240x320Thermometer builds the color-fast-240x320-thermometer style with the portraitthermometer layout.
func buildColorFast240x320Thermometer(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(snap, pol, ctx, d)
}

var ColorFast240x320OverviewStyle = def{
	name: "color-fast-240x320-overview",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 320, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast240x320Overview},
}

// buildColorFast240x320Overview builds the color-fast-240x320-overview style with the overview layout.
func buildColorFast240x320Overview(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(snap, pol, ctx, d)
}

var ColorFast240x320SparkStyle = def{
	name: "color-fast-240x320-spark",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 320, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast240x320Spark},
}

// buildColorFast240x320Spark builds the color-fast-240x320-spark style with the portraitspark layout.
func buildColorFast240x320Spark(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(snap, pol, ctx, d)
}

var ColorFast240x320HeatmapStyle = def{
	name: "color-fast-240x320-heatmap",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 320, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast240x320Heatmap},
}

// buildColorFast240x320Heatmap builds the color-fast-240x320-heatmap style with the portraitheatmap layout.
func buildColorFast240x320Heatmap(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(snap, pol, ctx, d)
}

var ColorFast240x320LEDsStyle = def{
	name: "color-fast-240x320-leds",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 320, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast240x320Leds},
}

// buildColorFast240x320Leds builds the color-fast-240x320-leds style with the portraitleds layout.
func buildColorFast240x320Leds(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(snap, pol, ctx, d)
}

var ColorFast240x320AvgThermoStyle = def{
	name: "color-fast-240x320-avg-thermo",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 320, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast240x320AvgThermo},
}

// buildColorFast240x320AvgThermo builds the color-fast-240x320-avg-thermo style with the portraitavgthermo layout.
func buildColorFast240x320AvgThermo(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(snap, pol, ctx, d)
}

var ColorFast240x320MinimalStyle = def{
	name: "color-fast-240x320-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 320, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast240x320Minimal},
}

// buildColorFast240x320Minimal builds the color-fast-240x320-minimal style with the minimal layout.
func buildColorFast240x320Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}
