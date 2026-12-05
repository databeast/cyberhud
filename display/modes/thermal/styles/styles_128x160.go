package styles

import (
	"github.com/databeast/cyberhud/display/modes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
)

// Thermal style declarations for 128x160 panels.

var MonoSlow128x160ThermometerStyle = def{
	name: "mono-slow-128x160-thermometer",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 160, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow128x160Thermometer},
}

// buildMonoSlow128x160Thermometer builds the mono-slow-128x160-thermometer style with the portraitthermometer layout.
func buildMonoSlow128x160Thermometer(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(snap, pol, ctx, d)
}

var MonoSlow128x160SparkStyle = def{
	name: "mono-slow-128x160-spark",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 160, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow128x160Spark},
}

// buildMonoSlow128x160Spark builds the mono-slow-128x160-spark style with the portraitspark layout.
func buildMonoSlow128x160Spark(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(snap, pol, ctx, d)
}

var MonoSlow128x160HeatmapStyle = def{
	name: "mono-slow-128x160-heatmap",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 160, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow128x160Heatmap},
}

// buildMonoSlow128x160Heatmap builds the mono-slow-128x160-heatmap style with the portraitheatmap layout.
func buildMonoSlow128x160Heatmap(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(snap, pol, ctx, d)
}

var MonoSlow128x160LEDsStyle = def{
	name: "mono-slow-128x160-leds",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 160, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow128x160Leds},
}

// buildMonoSlow128x160Leds builds the mono-slow-128x160-leds style with the portraitleds layout.
func buildMonoSlow128x160Leds(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(snap, pol, ctx, d)
}

var MonoSlow128x160AvgThermoStyle = def{
	name: "mono-slow-128x160-avg-thermo",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 160, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow128x160AvgThermo},
}

// buildMonoSlow128x160AvgThermo builds the mono-slow-128x160-avg-thermo style with the portraitavgthermo layout.
func buildMonoSlow128x160AvgThermo(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(snap, pol, ctx, d)
}

var MonoSlow128x160MinimalStyle = def{
	name: "mono-slow-128x160-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 160, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow128x160Minimal},
}

// buildMonoSlow128x160Minimal builds the mono-slow-128x160-minimal style with the minimal layout.
func buildMonoSlow128x160Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var GrayscaleSlow128x160ThermometerStyle = def{
	name: "grayscale-slow-128x160-thermometer",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 160, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow128x160Thermometer},
}

// buildGrayscaleSlow128x160Thermometer builds the grayscale-slow-128x160-thermometer style with the portraitthermometer layout.
func buildGrayscaleSlow128x160Thermometer(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(snap, pol, ctx, d)
}

var GrayscaleSlow128x160SparkStyle = def{
	name: "grayscale-slow-128x160-spark",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 160, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow128x160Spark},
}

// buildGrayscaleSlow128x160Spark builds the grayscale-slow-128x160-spark style with the portraitspark layout.
func buildGrayscaleSlow128x160Spark(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(snap, pol, ctx, d)
}

var GrayscaleSlow128x160HeatmapStyle = def{
	name: "grayscale-slow-128x160-heatmap",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 160, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow128x160Heatmap},
}

// buildGrayscaleSlow128x160Heatmap builds the grayscale-slow-128x160-heatmap style with the portraitheatmap layout.
func buildGrayscaleSlow128x160Heatmap(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(snap, pol, ctx, d)
}

var GrayscaleSlow128x160LEDsStyle = def{
	name: "grayscale-slow-128x160-leds",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 160, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow128x160Leds},
}

// buildGrayscaleSlow128x160Leds builds the grayscale-slow-128x160-leds style with the portraitleds layout.
func buildGrayscaleSlow128x160Leds(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(snap, pol, ctx, d)
}

var GrayscaleSlow128x160AvgThermoStyle = def{
	name: "grayscale-slow-128x160-avg-thermo",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 160, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow128x160AvgThermo},
}

// buildGrayscaleSlow128x160AvgThermo builds the grayscale-slow-128x160-avg-thermo style with the portraitavgthermo layout.
func buildGrayscaleSlow128x160AvgThermo(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(snap, pol, ctx, d)
}

var GrayscaleSlow128x160MinimalStyle = def{
	name: "grayscale-slow-128x160-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 160, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow128x160Minimal},
}

// buildGrayscaleSlow128x160Minimal builds the grayscale-slow-128x160-minimal style with the minimal layout.
func buildGrayscaleSlow128x160Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var GrayscaleFast128x160ThermometerStyle = def{
	name: "grayscale-fast-128x160-thermometer",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 160, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast128x160Thermometer},
}

// buildGrayscaleFast128x160Thermometer builds the grayscale-fast-128x160-thermometer style with the portraitthermometer layout.
func buildGrayscaleFast128x160Thermometer(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(snap, pol, ctx, d)
}

var GrayscaleFast128x160SparkStyle = def{
	name: "grayscale-fast-128x160-spark",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 160, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast128x160Spark},
}

// buildGrayscaleFast128x160Spark builds the grayscale-fast-128x160-spark style with the portraitspark layout.
func buildGrayscaleFast128x160Spark(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(snap, pol, ctx, d)
}

var GrayscaleFast128x160HeatmapStyle = def{
	name: "grayscale-fast-128x160-heatmap",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 160, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast128x160Heatmap},
}

// buildGrayscaleFast128x160Heatmap builds the grayscale-fast-128x160-heatmap style with the portraitheatmap layout.
func buildGrayscaleFast128x160Heatmap(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(snap, pol, ctx, d)
}

var GrayscaleFast128x160LEDsStyle = def{
	name: "grayscale-fast-128x160-leds",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 160, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast128x160Leds},
}

// buildGrayscaleFast128x160Leds builds the grayscale-fast-128x160-leds style with the portraitleds layout.
func buildGrayscaleFast128x160Leds(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(snap, pol, ctx, d)
}

var GrayscaleFast128x160AvgThermoStyle = def{
	name: "grayscale-fast-128x160-avg-thermo",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 160, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast128x160AvgThermo},
}

// buildGrayscaleFast128x160AvgThermo builds the grayscale-fast-128x160-avg-thermo style with the portraitavgthermo layout.
func buildGrayscaleFast128x160AvgThermo(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(snap, pol, ctx, d)
}

var GrayscaleFast128x160MinimalStyle = def{
	name: "grayscale-fast-128x160-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 160, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast128x160Minimal},
}

// buildGrayscaleFast128x160Minimal builds the grayscale-fast-128x160-minimal style with the minimal layout.
func buildGrayscaleFast128x160Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var ColorSlow128x160ThermometerStyle = def{
	name: "color-slow-128x160-thermometer",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 160, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow128x160Thermometer},
}

// buildColorSlow128x160Thermometer builds the color-slow-128x160-thermometer style with the portraitthermometer layout.
func buildColorSlow128x160Thermometer(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(snap, pol, ctx, d)
}

var ColorSlow128x160SparkStyle = def{
	name: "color-slow-128x160-spark",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 160, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow128x160Spark},
}

// buildColorSlow128x160Spark builds the color-slow-128x160-spark style with the portraitspark layout.
func buildColorSlow128x160Spark(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(snap, pol, ctx, d)
}

var ColorSlow128x160HeatmapStyle = def{
	name: "color-slow-128x160-heatmap",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 160, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow128x160Heatmap},
}

// buildColorSlow128x160Heatmap builds the color-slow-128x160-heatmap style with the portraitheatmap layout.
func buildColorSlow128x160Heatmap(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(snap, pol, ctx, d)
}

var ColorSlow128x160LEDsStyle = def{
	name: "color-slow-128x160-leds",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 160, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow128x160Leds},
}

// buildColorSlow128x160Leds builds the color-slow-128x160-leds style with the portraitleds layout.
func buildColorSlow128x160Leds(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(snap, pol, ctx, d)
}

var ColorSlow128x160AvgThermoStyle = def{
	name: "color-slow-128x160-avg-thermo",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 160, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow128x160AvgThermo},
}

// buildColorSlow128x160AvgThermo builds the color-slow-128x160-avg-thermo style with the portraitavgthermo layout.
func buildColorSlow128x160AvgThermo(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(snap, pol, ctx, d)
}

var ColorSlow128x160MinimalStyle = def{
	name: "color-slow-128x160-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 160, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow128x160Minimal},
}

// buildColorSlow128x160Minimal builds the color-slow-128x160-minimal style with the minimal layout.
func buildColorSlow128x160Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var ColorFast128x160ThermometerStyle = def{
	name: "color-fast-128x160-thermometer",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 160, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast128x160Thermometer},
}

// buildColorFast128x160Thermometer builds the color-fast-128x160-thermometer style with the portraitthermometer layout.
func buildColorFast128x160Thermometer(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(snap, pol, ctx, d)
}

var ColorFast128x160OverviewStyle = def{
	name: "color-fast-128x160-overview",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 160, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast128x160Overview},
}

// buildColorFast128x160Overview builds the color-fast-128x160-overview style with the overview layout.
func buildColorFast128x160Overview(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(snap, pol, ctx, d)
}

var ColorFast128x160SparkStyle = def{
	name: "color-fast-128x160-spark",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 160, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast128x160Spark},
}

// buildColorFast128x160Spark builds the color-fast-128x160-spark style with the portraitspark layout.
func buildColorFast128x160Spark(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(snap, pol, ctx, d)
}

var ColorFast128x160HeatmapStyle = def{
	name: "color-fast-128x160-heatmap",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 160, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast128x160Heatmap},
}

// buildColorFast128x160Heatmap builds the color-fast-128x160-heatmap style with the portraitheatmap layout.
func buildColorFast128x160Heatmap(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(snap, pol, ctx, d)
}

var ColorFast128x160LEDsStyle = def{
	name: "color-fast-128x160-leds",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 160, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast128x160Leds},
}

// buildColorFast128x160Leds builds the color-fast-128x160-leds style with the portraitleds layout.
func buildColorFast128x160Leds(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(snap, pol, ctx, d)
}

var ColorFast128x160AvgThermoStyle = def{
	name: "color-fast-128x160-avg-thermo",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 160, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast128x160AvgThermo},
}

// buildColorFast128x160AvgThermo builds the color-fast-128x160-avg-thermo style with the portraitavgthermo layout.
func buildColorFast128x160AvgThermo(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(snap, pol, ctx, d)
}

var ColorFast128x160MinimalStyle = def{
	name: "color-fast-128x160-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 160, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast128x160Minimal},
}

// buildColorFast128x160Minimal builds the color-fast-128x160-minimal style with the minimal layout.
func buildColorFast128x160Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var MonoSlow128x160CompactStyle = def{
	name: "mono-slow-128x160-compact",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 160, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow128x160Compact},
}

// buildMonoSlow128x160Compact builds the mono-slow-128x160-compact style with the compact layout.
func buildMonoSlow128x160Compact(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(snap, pol, ctx, d)
}

var GrayscaleSlow128x160CompactStyle = def{
	name: "grayscale-slow-128x160-compact",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 160, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow128x160Compact},
}

// buildGrayscaleSlow128x160Compact builds the grayscale-slow-128x160-compact style with the compact layout.
func buildGrayscaleSlow128x160Compact(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(snap, pol, ctx, d)
}

var GrayscaleFast128x160CompactStyle = def{
	name: "grayscale-fast-128x160-compact",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 160, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast128x160Compact},
}

// buildGrayscaleFast128x160Compact builds the grayscale-fast-128x160-compact style with the compact layout.
func buildGrayscaleFast128x160Compact(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(snap, pol, ctx, d)
}

var ColorSlow128x160CompactStyle = def{
	name: "color-slow-128x160-compact",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 160, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow128x160Compact},
}

// buildColorSlow128x160Compact builds the color-slow-128x160-compact style with the compact layout.
func buildColorSlow128x160Compact(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(snap, pol, ctx, d)
}

var ColorFast128x160CompactStyle = def{
	name: "color-fast-128x160-compact",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 160, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast128x160Compact},
}

// buildColorFast128x160Compact builds the color-fast-128x160-compact style with the compact layout.
func buildColorFast128x160Compact(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(snap, pol, ctx, d)
}
