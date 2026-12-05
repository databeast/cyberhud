package styles

import (
	"github.com/databeast/cyberhud/display/modes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
)

// Thermal style declarations for 80x160 panels.

var MonoSlow80x160ThermometerStyle = def{
	name: "mono-slow-80x160-thermometer",
	reqs: style.SurfaceRequirements{MinWidth: 80, MinHeight: 160, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow80x160Thermometer},
}

// buildMonoSlow80x160Thermometer builds the mono-slow-80x160-thermometer style with the portraitthermometer layout.
func buildMonoSlow80x160Thermometer(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(snap, pol, ctx, d)
}

var MonoSlow80x160SparkStyle = def{
	name: "mono-slow-80x160-spark",
	reqs: style.SurfaceRequirements{MinWidth: 80, MinHeight: 160, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow80x160Spark},
}

// buildMonoSlow80x160Spark builds the mono-slow-80x160-spark style with the portraitspark layout.
func buildMonoSlow80x160Spark(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(snap, pol, ctx, d)
}

var MonoSlow80x160HeatmapStyle = def{
	name: "mono-slow-80x160-heatmap",
	reqs: style.SurfaceRequirements{MinWidth: 80, MinHeight: 160, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow80x160Heatmap},
}

// buildMonoSlow80x160Heatmap builds the mono-slow-80x160-heatmap style with the portraitheatmap layout.
func buildMonoSlow80x160Heatmap(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(snap, pol, ctx, d)
}

var MonoSlow80x160LEDsStyle = def{
	name: "mono-slow-80x160-leds",
	reqs: style.SurfaceRequirements{MinWidth: 80, MinHeight: 160, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow80x160Leds},
}

// buildMonoSlow80x160Leds builds the mono-slow-80x160-leds style with the portraitleds layout.
func buildMonoSlow80x160Leds(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(snap, pol, ctx, d)
}

var MonoSlow80x160AvgThermoStyle = def{
	name: "mono-slow-80x160-avg-thermo",
	reqs: style.SurfaceRequirements{MinWidth: 80, MinHeight: 160, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow80x160AvgThermo},
}

// buildMonoSlow80x160AvgThermo builds the mono-slow-80x160-avg-thermo style with the portraitavgthermo layout.
func buildMonoSlow80x160AvgThermo(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(snap, pol, ctx, d)
}

var MonoSlow80x160MinimalStyle = def{
	name: "mono-slow-80x160-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 80, MinHeight: 160, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow80x160Minimal},
}

// buildMonoSlow80x160Minimal builds the mono-slow-80x160-minimal style with the minimal layout.
func buildMonoSlow80x160Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var GrayscaleSlow80x160ThermometerStyle = def{
	name: "grayscale-slow-80x160-thermometer",
	reqs: style.SurfaceRequirements{MinWidth: 80, MinHeight: 160, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow80x160Thermometer},
}

// buildGrayscaleSlow80x160Thermometer builds the grayscale-slow-80x160-thermometer style with the portraitthermometer layout.
func buildGrayscaleSlow80x160Thermometer(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(snap, pol, ctx, d)
}

var GrayscaleSlow80x160SparkStyle = def{
	name: "grayscale-slow-80x160-spark",
	reqs: style.SurfaceRequirements{MinWidth: 80, MinHeight: 160, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow80x160Spark},
}

// buildGrayscaleSlow80x160Spark builds the grayscale-slow-80x160-spark style with the portraitspark layout.
func buildGrayscaleSlow80x160Spark(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(snap, pol, ctx, d)
}

var GrayscaleSlow80x160HeatmapStyle = def{
	name: "grayscale-slow-80x160-heatmap",
	reqs: style.SurfaceRequirements{MinWidth: 80, MinHeight: 160, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow80x160Heatmap},
}

// buildGrayscaleSlow80x160Heatmap builds the grayscale-slow-80x160-heatmap style with the portraitheatmap layout.
func buildGrayscaleSlow80x160Heatmap(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(snap, pol, ctx, d)
}

var GrayscaleSlow80x160LEDsStyle = def{
	name: "grayscale-slow-80x160-leds",
	reqs: style.SurfaceRequirements{MinWidth: 80, MinHeight: 160, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow80x160Leds},
}

// buildGrayscaleSlow80x160Leds builds the grayscale-slow-80x160-leds style with the portraitleds layout.
func buildGrayscaleSlow80x160Leds(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(snap, pol, ctx, d)
}

var GrayscaleSlow80x160AvgThermoStyle = def{
	name: "grayscale-slow-80x160-avg-thermo",
	reqs: style.SurfaceRequirements{MinWidth: 80, MinHeight: 160, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow80x160AvgThermo},
}

// buildGrayscaleSlow80x160AvgThermo builds the grayscale-slow-80x160-avg-thermo style with the portraitavgthermo layout.
func buildGrayscaleSlow80x160AvgThermo(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(snap, pol, ctx, d)
}

var GrayscaleSlow80x160MinimalStyle = def{
	name: "grayscale-slow-80x160-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 80, MinHeight: 160, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow80x160Minimal},
}

// buildGrayscaleSlow80x160Minimal builds the grayscale-slow-80x160-minimal style with the minimal layout.
func buildGrayscaleSlow80x160Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var GrayscaleFast80x160ThermometerStyle = def{
	name: "grayscale-fast-80x160-thermometer",
	reqs: style.SurfaceRequirements{MinWidth: 80, MinHeight: 160, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast80x160Thermometer},
}

// buildGrayscaleFast80x160Thermometer builds the grayscale-fast-80x160-thermometer style with the portraitthermometer layout.
func buildGrayscaleFast80x160Thermometer(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(snap, pol, ctx, d)
}

var GrayscaleFast80x160SparkStyle = def{
	name: "grayscale-fast-80x160-spark",
	reqs: style.SurfaceRequirements{MinWidth: 80, MinHeight: 160, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast80x160Spark},
}

// buildGrayscaleFast80x160Spark builds the grayscale-fast-80x160-spark style with the portraitspark layout.
func buildGrayscaleFast80x160Spark(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(snap, pol, ctx, d)
}

var GrayscaleFast80x160HeatmapStyle = def{
	name: "grayscale-fast-80x160-heatmap",
	reqs: style.SurfaceRequirements{MinWidth: 80, MinHeight: 160, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast80x160Heatmap},
}

// buildGrayscaleFast80x160Heatmap builds the grayscale-fast-80x160-heatmap style with the portraitheatmap layout.
func buildGrayscaleFast80x160Heatmap(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(snap, pol, ctx, d)
}

var GrayscaleFast80x160LEDsStyle = def{
	name: "grayscale-fast-80x160-leds",
	reqs: style.SurfaceRequirements{MinWidth: 80, MinHeight: 160, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast80x160Leds},
}

// buildGrayscaleFast80x160Leds builds the grayscale-fast-80x160-leds style with the portraitleds layout.
func buildGrayscaleFast80x160Leds(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(snap, pol, ctx, d)
}

var GrayscaleFast80x160AvgThermoStyle = def{
	name: "grayscale-fast-80x160-avg-thermo",
	reqs: style.SurfaceRequirements{MinWidth: 80, MinHeight: 160, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast80x160AvgThermo},
}

// buildGrayscaleFast80x160AvgThermo builds the grayscale-fast-80x160-avg-thermo style with the portraitavgthermo layout.
func buildGrayscaleFast80x160AvgThermo(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(snap, pol, ctx, d)
}

var GrayscaleFast80x160MinimalStyle = def{
	name: "grayscale-fast-80x160-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 80, MinHeight: 160, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast80x160Minimal},
}

// buildGrayscaleFast80x160Minimal builds the grayscale-fast-80x160-minimal style with the minimal layout.
func buildGrayscaleFast80x160Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var ColorSlow80x160ThermometerStyle = def{
	name: "color-slow-80x160-thermometer",
	reqs: style.SurfaceRequirements{MinWidth: 80, MinHeight: 160, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow80x160Thermometer},
}

// buildColorSlow80x160Thermometer builds the color-slow-80x160-thermometer style with the portraitthermometer layout.
func buildColorSlow80x160Thermometer(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(snap, pol, ctx, d)
}

var ColorSlow80x160SparkStyle = def{
	name: "color-slow-80x160-spark",
	reqs: style.SurfaceRequirements{MinWidth: 80, MinHeight: 160, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow80x160Spark},
}

// buildColorSlow80x160Spark builds the color-slow-80x160-spark style with the portraitspark layout.
func buildColorSlow80x160Spark(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(snap, pol, ctx, d)
}

var ColorSlow80x160HeatmapStyle = def{
	name: "color-slow-80x160-heatmap",
	reqs: style.SurfaceRequirements{MinWidth: 80, MinHeight: 160, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow80x160Heatmap},
}

// buildColorSlow80x160Heatmap builds the color-slow-80x160-heatmap style with the portraitheatmap layout.
func buildColorSlow80x160Heatmap(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(snap, pol, ctx, d)
}

var ColorSlow80x160LEDsStyle = def{
	name: "color-slow-80x160-leds",
	reqs: style.SurfaceRequirements{MinWidth: 80, MinHeight: 160, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow80x160Leds},
}

// buildColorSlow80x160Leds builds the color-slow-80x160-leds style with the portraitleds layout.
func buildColorSlow80x160Leds(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(snap, pol, ctx, d)
}

var ColorSlow80x160AvgThermoStyle = def{
	name: "color-slow-80x160-avg-thermo",
	reqs: style.SurfaceRequirements{MinWidth: 80, MinHeight: 160, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow80x160AvgThermo},
}

// buildColorSlow80x160AvgThermo builds the color-slow-80x160-avg-thermo style with the portraitavgthermo layout.
func buildColorSlow80x160AvgThermo(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(snap, pol, ctx, d)
}

var ColorSlow80x160MinimalStyle = def{
	name: "color-slow-80x160-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 80, MinHeight: 160, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow80x160Minimal},
}

// buildColorSlow80x160Minimal builds the color-slow-80x160-minimal style with the minimal layout.
func buildColorSlow80x160Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var ColorFast80x160ThermometerStyle = def{
	name: "color-fast-80x160-thermometer",
	reqs: style.SurfaceRequirements{MinWidth: 80, MinHeight: 160, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast80x160Thermometer},
}

// buildColorFast80x160Thermometer builds the color-fast-80x160-thermometer style with the portraitthermometer layout.
func buildColorFast80x160Thermometer(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(snap, pol, ctx, d)
}

var ColorFast80x160SparkStyle = def{
	name: "color-fast-80x160-spark",
	reqs: style.SurfaceRequirements{MinWidth: 80, MinHeight: 160, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast80x160Spark},
}

// buildColorFast80x160Spark builds the color-fast-80x160-spark style with the portraitspark layout.
func buildColorFast80x160Spark(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(snap, pol, ctx, d)
}

var ColorFast80x160HeatmapStyle = def{
	name: "color-fast-80x160-heatmap",
	reqs: style.SurfaceRequirements{MinWidth: 80, MinHeight: 160, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast80x160Heatmap},
}

// buildColorFast80x160Heatmap builds the color-fast-80x160-heatmap style with the portraitheatmap layout.
func buildColorFast80x160Heatmap(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(snap, pol, ctx, d)
}

var ColorFast80x160LEDsStyle = def{
	name: "color-fast-80x160-leds",
	reqs: style.SurfaceRequirements{MinWidth: 80, MinHeight: 160, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast80x160Leds},
}

// buildColorFast80x160Leds builds the color-fast-80x160-leds style with the portraitleds layout.
func buildColorFast80x160Leds(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(snap, pol, ctx, d)
}

var ColorFast80x160AvgThermoStyle = def{
	name: "color-fast-80x160-avg-thermo",
	reqs: style.SurfaceRequirements{MinWidth: 80, MinHeight: 160, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast80x160AvgThermo},
}

// buildColorFast80x160AvgThermo builds the color-fast-80x160-avg-thermo style with the portraitavgthermo layout.
func buildColorFast80x160AvgThermo(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(snap, pol, ctx, d)
}

var ColorFast80x160MinimalStyle = def{
	name: "color-fast-80x160-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 80, MinHeight: 160, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast80x160Minimal},
}

// buildColorFast80x160Minimal builds the color-fast-80x160-minimal style with the minimal layout.
func buildColorFast80x160Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}
