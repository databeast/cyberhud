package styles

import (
	"github.com/databeast/cyberhud/displaymodes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
)

// Thermal style declarations for 122x250 panels.

var MonoSlow122x250OverviewStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 122, H: 250, Sub: "overview"},
	p:  Params{BuildFn: buildMonoSlow122x250Overview},
}

// buildMonoSlow122x250Overview builds the mono-slow-122x250-overview style with the overview layout.
func buildMonoSlow122x250Overview(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(v, ctx, d)
}

var GrayscaleSlow122x250ThermometerStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 122, H: 250, Sub: "thermometer"},
	p:  Params{BuildFn: buildGrayscaleSlow122x250Thermometer},
}

// buildGrayscaleSlow122x250Thermometer builds the grayscale-slow-122x250-thermometer style with the portraitthermometer layout.
func buildGrayscaleSlow122x250Thermometer(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(v, ctx, d)
}

var GrayscaleSlow122x250SparkStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 122, H: 250, Sub: "spark"},
	p:  Params{BuildFn: buildGrayscaleSlow122x250Spark},
}

// buildGrayscaleSlow122x250Spark builds the grayscale-slow-122x250-spark style with the portraitspark layout.
func buildGrayscaleSlow122x250Spark(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(v, ctx, d)
}

var GrayscaleSlow122x250HeatmapStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 122, H: 250, Sub: "heatmap"},
	p:  Params{BuildFn: buildGrayscaleSlow122x250Heatmap},
}

// buildGrayscaleSlow122x250Heatmap builds the grayscale-slow-122x250-heatmap style with the portraitheatmap layout.
func buildGrayscaleSlow122x250Heatmap(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(v, ctx, d)
}

var GrayscaleSlow122x250LEDsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 122, H: 250, Sub: "leds"},
	p:  Params{BuildFn: buildGrayscaleSlow122x250Leds},
}

// buildGrayscaleSlow122x250Leds builds the grayscale-slow-122x250-leds style with the portraitleds layout.
func buildGrayscaleSlow122x250Leds(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(v, ctx, d)
}

var GrayscaleSlow122x250AvgThermoStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 122, H: 250, Sub: "avg-thermo"},
	p:  Params{BuildFn: buildGrayscaleSlow122x250AvgThermo},
}

// buildGrayscaleSlow122x250AvgThermo builds the grayscale-slow-122x250-avg-thermo style with the portraitavgthermo layout.
func buildGrayscaleSlow122x250AvgThermo(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(v, ctx, d)
}

var GrayscaleSlow122x250MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 122, H: 250, Sub: "minimal"},
	p:  Params{BuildFn: buildGrayscaleSlow122x250Minimal},
}

// buildGrayscaleSlow122x250Minimal builds the grayscale-slow-122x250-minimal style with the minimal layout.
func buildGrayscaleSlow122x250Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var ColorSlow122x250ThermometerStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 122, H: 250, Sub: "thermometer"},
	p:  Params{BuildFn: buildColorSlow122x250Thermometer},
}

// buildColorSlow122x250Thermometer builds the color-slow-122x250-thermometer style with the portraitthermometer layout.
func buildColorSlow122x250Thermometer(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitThermometerStyle(v, ctx, d)
}

var ColorSlow122x250SparkStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 122, H: 250, Sub: "spark"},
	p:  Params{BuildFn: buildColorSlow122x250Spark},
}

// buildColorSlow122x250Spark builds the color-slow-122x250-spark style with the portraitspark layout.
func buildColorSlow122x250Spark(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitSparkStyle(v, ctx, d)
}

var ColorSlow122x250HeatmapStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 122, H: 250, Sub: "heatmap"},
	p:  Params{BuildFn: buildColorSlow122x250Heatmap},
}

// buildColorSlow122x250Heatmap builds the color-slow-122x250-heatmap style with the portraitheatmap layout.
func buildColorSlow122x250Heatmap(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitHeatmapStyle(v, ctx, d)
}

var ColorSlow122x250LEDsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 122, H: 250, Sub: "leds"},
	p:  Params{BuildFn: buildColorSlow122x250Leds},
}

// buildColorSlow122x250Leds builds the color-slow-122x250-leds style with the portraitleds layout.
func buildColorSlow122x250Leds(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitLEDsStyle(v, ctx, d)
}

var ColorSlow122x250AvgThermoStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 122, H: 250, Sub: "avg-thermo"},
	p:  Params{BuildFn: buildColorSlow122x250AvgThermo},
}

// buildColorSlow122x250AvgThermo builds the color-slow-122x250-avg-thermo style with the portraitavgthermo layout.
func buildColorSlow122x250AvgThermo(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildPortraitAvgThermoStyle(v, ctx, d)
}

var ColorSlow122x250MinimalStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 122, H: 250, Sub: "minimal"},
	p:  Params{BuildFn: buildColorSlow122x250Minimal},
}

// buildColorSlow122x250Minimal builds the color-slow-122x250-minimal style with the minimal layout.
func buildColorSlow122x250Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var MonoSlow122x250FansStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 122, H: 250, Sub: "fans"},
	p:  Params{BuildFn: buildMonoSlow122x250Fans},
}

// buildMonoSlow122x250Fans builds the mono-slow-122x250-fans style with the fans layout.
func buildMonoSlow122x250Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var GrayscaleSlow122x250FansStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 122, H: 250, Sub: "fans"},
	p:  Params{BuildFn: buildGrayscaleSlow122x250Fans},
}

// buildGrayscaleSlow122x250Fans builds the grayscale-slow-122x250-fans style with the fans layout.
func buildGrayscaleSlow122x250Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var ColorSlow122x250FansStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 122, H: 250, Sub: "fans"},
	p:  Params{BuildFn: buildColorSlow122x250Fans},
}

// buildColorSlow122x250Fans builds the color-slow-122x250-fans style with the fans layout.
func buildColorSlow122x250Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}
