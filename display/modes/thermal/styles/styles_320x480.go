package styles

import (
	"github.com/databeast/cyberhud/display/modes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
)

// Thermal style declarations for 320x480 panels.

var MonoSlow320x480ThermometerStyle = def{
	name: "mono-slow-320x480-thermometer",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 480, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow320x480Thermometer},
}

// buildMonoSlow320x480Thermometer builds the mono-slow-320x480-thermometer style with the portraitthermometer layout.
func buildMonoSlow320x480Thermometer(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(snap, pol, ctx, d)
}

var MonoSlow320x480SparkStyle = def{
	name: "mono-slow-320x480-spark",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 480, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow320x480Spark},
}

// buildMonoSlow320x480Spark builds the mono-slow-320x480-spark style with the portraitspark layout.
func buildMonoSlow320x480Spark(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(snap, pol, ctx, d)
}

var MonoSlow320x480HeatmapStyle = def{
	name: "mono-slow-320x480-heatmap",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 480, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow320x480Heatmap},
}

// buildMonoSlow320x480Heatmap builds the mono-slow-320x480-heatmap style with the portraitheatmap layout.
func buildMonoSlow320x480Heatmap(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(snap, pol, ctx, d)
}

var MonoSlow320x480LEDsStyle = def{
	name: "mono-slow-320x480-leds",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 480, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow320x480Leds},
}

// buildMonoSlow320x480Leds builds the mono-slow-320x480-leds style with the portraitleds layout.
func buildMonoSlow320x480Leds(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(snap, pol, ctx, d)
}

var MonoSlow320x480AvgThermoStyle = def{
	name: "mono-slow-320x480-avg-thermo",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 480, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow320x480AvgThermo},
}

// buildMonoSlow320x480AvgThermo builds the mono-slow-320x480-avg-thermo style with the portraitavgthermo layout.
func buildMonoSlow320x480AvgThermo(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(snap, pol, ctx, d)
}

var MonoSlow320x480MinimalStyle = def{
	name: "mono-slow-320x480-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 480, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow320x480Minimal},
}

// buildMonoSlow320x480Minimal builds the mono-slow-320x480-minimal style with the minimal layout.
func buildMonoSlow320x480Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var GrayscaleSlow320x480ThermometerStyle = def{
	name: "grayscale-slow-320x480-thermometer",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 480, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow320x480Thermometer},
}

// buildGrayscaleSlow320x480Thermometer builds the grayscale-slow-320x480-thermometer style with the portraitthermometer layout.
func buildGrayscaleSlow320x480Thermometer(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(snap, pol, ctx, d)
}

var GrayscaleSlow320x480SparkStyle = def{
	name: "grayscale-slow-320x480-spark",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 480, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow320x480Spark},
}

// buildGrayscaleSlow320x480Spark builds the grayscale-slow-320x480-spark style with the portraitspark layout.
func buildGrayscaleSlow320x480Spark(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(snap, pol, ctx, d)
}

var GrayscaleSlow320x480HeatmapStyle = def{
	name: "grayscale-slow-320x480-heatmap",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 480, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow320x480Heatmap},
}

// buildGrayscaleSlow320x480Heatmap builds the grayscale-slow-320x480-heatmap style with the portraitheatmap layout.
func buildGrayscaleSlow320x480Heatmap(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(snap, pol, ctx, d)
}

var GrayscaleSlow320x480LEDsStyle = def{
	name: "grayscale-slow-320x480-leds",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 480, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow320x480Leds},
}

// buildGrayscaleSlow320x480Leds builds the grayscale-slow-320x480-leds style with the portraitleds layout.
func buildGrayscaleSlow320x480Leds(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(snap, pol, ctx, d)
}

var GrayscaleSlow320x480AvgThermoStyle = def{
	name: "grayscale-slow-320x480-avg-thermo",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 480, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow320x480AvgThermo},
}

// buildGrayscaleSlow320x480AvgThermo builds the grayscale-slow-320x480-avg-thermo style with the portraitavgthermo layout.
func buildGrayscaleSlow320x480AvgThermo(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(snap, pol, ctx, d)
}

var GrayscaleSlow320x480MinimalStyle = def{
	name: "grayscale-slow-320x480-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 480, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow320x480Minimal},
}

// buildGrayscaleSlow320x480Minimal builds the grayscale-slow-320x480-minimal style with the minimal layout.
func buildGrayscaleSlow320x480Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var GrayscaleFast320x480ThermometerStyle = def{
	name: "grayscale-fast-320x480-thermometer",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 480, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast320x480Thermometer},
}

// buildGrayscaleFast320x480Thermometer builds the grayscale-fast-320x480-thermometer style with the portraitthermometer layout.
func buildGrayscaleFast320x480Thermometer(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(snap, pol, ctx, d)
}

var GrayscaleFast320x480SparkStyle = def{
	name: "grayscale-fast-320x480-spark",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 480, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast320x480Spark},
}

// buildGrayscaleFast320x480Spark builds the grayscale-fast-320x480-spark style with the portraitspark layout.
func buildGrayscaleFast320x480Spark(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(snap, pol, ctx, d)
}

var GrayscaleFast320x480HeatmapStyle = def{
	name: "grayscale-fast-320x480-heatmap",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 480, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast320x480Heatmap},
}

// buildGrayscaleFast320x480Heatmap builds the grayscale-fast-320x480-heatmap style with the portraitheatmap layout.
func buildGrayscaleFast320x480Heatmap(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(snap, pol, ctx, d)
}

var GrayscaleFast320x480LEDsStyle = def{
	name: "grayscale-fast-320x480-leds",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 480, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast320x480Leds},
}

// buildGrayscaleFast320x480Leds builds the grayscale-fast-320x480-leds style with the portraitleds layout.
func buildGrayscaleFast320x480Leds(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(snap, pol, ctx, d)
}

var GrayscaleFast320x480AvgThermoStyle = def{
	name: "grayscale-fast-320x480-avg-thermo",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 480, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast320x480AvgThermo},
}

// buildGrayscaleFast320x480AvgThermo builds the grayscale-fast-320x480-avg-thermo style with the portraitavgthermo layout.
func buildGrayscaleFast320x480AvgThermo(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(snap, pol, ctx, d)
}

var GrayscaleFast320x480MinimalStyle = def{
	name: "grayscale-fast-320x480-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 480, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast320x480Minimal},
}

// buildGrayscaleFast320x480Minimal builds the grayscale-fast-320x480-minimal style with the minimal layout.
func buildGrayscaleFast320x480Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var ColorSlow320x480ThermometerStyle = def{
	name: "color-slow-320x480-thermometer",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 480, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow320x480Thermometer},
}

// buildColorSlow320x480Thermometer builds the color-slow-320x480-thermometer style with the portraitthermometer layout.
func buildColorSlow320x480Thermometer(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(snap, pol, ctx, d)
}

var ColorSlow320x480SparkStyle = def{
	name: "color-slow-320x480-spark",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 480, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow320x480Spark},
}

// buildColorSlow320x480Spark builds the color-slow-320x480-spark style with the portraitspark layout.
func buildColorSlow320x480Spark(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(snap, pol, ctx, d)
}

var ColorSlow320x480HeatmapStyle = def{
	name: "color-slow-320x480-heatmap",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 480, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow320x480Heatmap},
}

// buildColorSlow320x480Heatmap builds the color-slow-320x480-heatmap style with the portraitheatmap layout.
func buildColorSlow320x480Heatmap(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(snap, pol, ctx, d)
}

var ColorSlow320x480LEDsStyle = def{
	name: "color-slow-320x480-leds",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 480, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow320x480Leds},
}

// buildColorSlow320x480Leds builds the color-slow-320x480-leds style with the portraitleds layout.
func buildColorSlow320x480Leds(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(snap, pol, ctx, d)
}

var ColorSlow320x480AvgThermoStyle = def{
	name: "color-slow-320x480-avg-thermo",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 480, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow320x480AvgThermo},
}

// buildColorSlow320x480AvgThermo builds the color-slow-320x480-avg-thermo style with the portraitavgthermo layout.
func buildColorSlow320x480AvgThermo(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(snap, pol, ctx, d)
}

var ColorSlow320x480MinimalStyle = def{
	name: "color-slow-320x480-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 480, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow320x480Minimal},
}

// buildColorSlow320x480Minimal builds the color-slow-320x480-minimal style with the minimal layout.
func buildColorSlow320x480Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var ColorFast320x480ThermometerStyle = def{
	name: "color-fast-320x480-thermometer",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 480, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast320x480Thermometer},
}

// buildColorFast320x480Thermometer builds the color-fast-320x480-thermometer style with the portraitthermometer layout.
func buildColorFast320x480Thermometer(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(snap, pol, ctx, d)
}

var ColorFast320x480SparkStyle = def{
	name: "color-fast-320x480-spark",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 480, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast320x480Spark},
}

// buildColorFast320x480Spark builds the color-fast-320x480-spark style with the portraitspark layout.
func buildColorFast320x480Spark(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(snap, pol, ctx, d)
}

var ColorFast320x480HeatmapStyle = def{
	name: "color-fast-320x480-heatmap",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 480, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast320x480Heatmap},
}

// buildColorFast320x480Heatmap builds the color-fast-320x480-heatmap style with the portraitheatmap layout.
func buildColorFast320x480Heatmap(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(snap, pol, ctx, d)
}

var ColorFast320x480LEDsStyle = def{
	name: "color-fast-320x480-leds",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 480, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast320x480Leds},
}

// buildColorFast320x480Leds builds the color-fast-320x480-leds style with the portraitleds layout.
func buildColorFast320x480Leds(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(snap, pol, ctx, d)
}

var ColorFast320x480AvgThermoStyle = def{
	name: "color-fast-320x480-avg-thermo",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 480, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast320x480AvgThermo},
}

// buildColorFast320x480AvgThermo builds the color-fast-320x480-avg-thermo style with the portraitavgthermo layout.
func buildColorFast320x480AvgThermo(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(snap, pol, ctx, d)
}

var ColorFast320x480MinimalStyle = def{
	name: "color-fast-320x480-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 480, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast320x480Minimal},
}

// buildColorFast320x480Minimal builds the color-fast-320x480-minimal style with the minimal layout.
func buildColorFast320x480Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}
