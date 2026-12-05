package styles

import (
	"github.com/databeast/cyberhud/display/modes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
)

// Thermal style declarations for 122x250 panels.

var MonoSlow122x250OverviewStyle = def{
	name: "mono-slow-122x250-overview",
	reqs: style.SurfaceRequirements{MinWidth: 122, MinHeight: 250, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow122x250Overview},
}

// buildMonoSlow122x250Overview builds the mono-slow-122x250-overview style with the overview layout.
func buildMonoSlow122x250Overview(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(snap, pol, ctx, d)
}

var GrayscaleSlow122x250ThermometerStyle = def{
	name: "grayscale-slow-122x250-thermometer",
	reqs: style.SurfaceRequirements{MinWidth: 122, MinHeight: 250, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow122x250Thermometer},
}

// buildGrayscaleSlow122x250Thermometer builds the grayscale-slow-122x250-thermometer style with the portraitthermometer layout.
func buildGrayscaleSlow122x250Thermometer(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(snap, pol, ctx, d)
}

var GrayscaleSlow122x250SparkStyle = def{
	name: "grayscale-slow-122x250-spark",
	reqs: style.SurfaceRequirements{MinWidth: 122, MinHeight: 250, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow122x250Spark},
}

// buildGrayscaleSlow122x250Spark builds the grayscale-slow-122x250-spark style with the portraitspark layout.
func buildGrayscaleSlow122x250Spark(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(snap, pol, ctx, d)
}

var GrayscaleSlow122x250HeatmapStyle = def{
	name: "grayscale-slow-122x250-heatmap",
	reqs: style.SurfaceRequirements{MinWidth: 122, MinHeight: 250, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow122x250Heatmap},
}

// buildGrayscaleSlow122x250Heatmap builds the grayscale-slow-122x250-heatmap style with the portraitheatmap layout.
func buildGrayscaleSlow122x250Heatmap(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(snap, pol, ctx, d)
}

var GrayscaleSlow122x250LEDsStyle = def{
	name: "grayscale-slow-122x250-leds",
	reqs: style.SurfaceRequirements{MinWidth: 122, MinHeight: 250, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow122x250Leds},
}

// buildGrayscaleSlow122x250Leds builds the grayscale-slow-122x250-leds style with the portraitleds layout.
func buildGrayscaleSlow122x250Leds(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(snap, pol, ctx, d)
}

var GrayscaleSlow122x250AvgThermoStyle = def{
	name: "grayscale-slow-122x250-avg-thermo",
	reqs: style.SurfaceRequirements{MinWidth: 122, MinHeight: 250, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow122x250AvgThermo},
}

// buildGrayscaleSlow122x250AvgThermo builds the grayscale-slow-122x250-avg-thermo style with the portraitavgthermo layout.
func buildGrayscaleSlow122x250AvgThermo(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(snap, pol, ctx, d)
}

var GrayscaleSlow122x250MinimalStyle = def{
	name: "grayscale-slow-122x250-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 122, MinHeight: 250, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow122x250Minimal},
}

// buildGrayscaleSlow122x250Minimal builds the grayscale-slow-122x250-minimal style with the minimal layout.
func buildGrayscaleSlow122x250Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var ColorSlow122x250ThermometerStyle = def{
	name: "color-slow-122x250-thermometer",
	reqs: style.SurfaceRequirements{MinWidth: 122, MinHeight: 250, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow122x250Thermometer},
}

// buildColorSlow122x250Thermometer builds the color-slow-122x250-thermometer style with the portraitthermometer layout.
func buildColorSlow122x250Thermometer(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(snap, pol, ctx, d)
}

var ColorSlow122x250SparkStyle = def{
	name: "color-slow-122x250-spark",
	reqs: style.SurfaceRequirements{MinWidth: 122, MinHeight: 250, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow122x250Spark},
}

// buildColorSlow122x250Spark builds the color-slow-122x250-spark style with the portraitspark layout.
func buildColorSlow122x250Spark(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(snap, pol, ctx, d)
}

var ColorSlow122x250HeatmapStyle = def{
	name: "color-slow-122x250-heatmap",
	reqs: style.SurfaceRequirements{MinWidth: 122, MinHeight: 250, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow122x250Heatmap},
}

// buildColorSlow122x250Heatmap builds the color-slow-122x250-heatmap style with the portraitheatmap layout.
func buildColorSlow122x250Heatmap(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(snap, pol, ctx, d)
}

var ColorSlow122x250LEDsStyle = def{
	name: "color-slow-122x250-leds",
	reqs: style.SurfaceRequirements{MinWidth: 122, MinHeight: 250, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow122x250Leds},
}

// buildColorSlow122x250Leds builds the color-slow-122x250-leds style with the portraitleds layout.
func buildColorSlow122x250Leds(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(snap, pol, ctx, d)
}

var ColorSlow122x250AvgThermoStyle = def{
	name: "color-slow-122x250-avg-thermo",
	reqs: style.SurfaceRequirements{MinWidth: 122, MinHeight: 250, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow122x250AvgThermo},
}

// buildColorSlow122x250AvgThermo builds the color-slow-122x250-avg-thermo style with the portraitavgthermo layout.
func buildColorSlow122x250AvgThermo(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(snap, pol, ctx, d)
}

var ColorSlow122x250MinimalStyle = def{
	name: "color-slow-122x250-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 122, MinHeight: 250, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow122x250Minimal},
}

// buildColorSlow122x250Minimal builds the color-slow-122x250-minimal style with the minimal layout.
func buildColorSlow122x250Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}
