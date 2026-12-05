package styles

import (
	"github.com/databeast/cyberhud/display/modes/clock/source"
	"github.com/databeast/cyberhud/display/style"
)

// Clock style declarations for 240x240 panels.
//
// Each entry is a hand-tweakable declaration over the core layouts in
// core.go: adjust its Params (font tier, row toggles, Fast/Color layout
// selection) or attach a bespoke BuildFn to tune the clock's look for
// this specific resolution and PPI.

var MonoSlow240x240Style = styleDef{
	name: "mono-slow-240x240",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 240, Capability: style.MonoSlow},
}

var GrayscaleSlow240x240Style = styleDef{
	name: "grayscale-slow-240x240",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 240, Capability: style.GrayscaleSlow},
}

var GrayscaleFast240x240Style = styleDef{
	name: "grayscale-fast-240x240",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 240, Capability: style.GrayscaleFast},
	p:    Params{Fast: true},
}

var ColorSlow240x240Style = styleDef{
	name: "color-slow-240x240",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 240, Capability: style.ColorSlow},
}

var ColorMedium240x240Style = styleDef{
	name: "color-fast-240x240",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 240, Capability: style.ColorFast},
	p:    Params{Fast: true, Color: true},
}

// ColorFast240x240OdometerStyle is the 240x240 clock on odometer wheels.
var ColorFast240x240OdometerStyle = styleDef{
	name: "color-fast-240x240-odometer",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 240, Capability: style.ColorFast},
	p:    Params{Fast: true, Color: true, Cadence: OdometerCadence, BuildFn: buildColorFast240x240Odometer},
}

func buildColorFast240x240Odometer(data source.ClockData, pol source.Policy, ctx style.StyleContext, d styleDef) style.ViewData {
	return odometerBuild(data, pol, ctx, d)
}

// GrayscaleFast240x240OdometerStyle is the 240x240 clock on odometer wheels.
var GrayscaleFast240x240OdometerStyle = styleDef{
	name: "grayscale-fast-240x240-odometer",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 240, Capability: style.GrayscaleFast},
	p:    Params{Fast: true, Cadence: OdometerCadence, BuildFn: buildGrayscaleFast240x240Odometer},
}

func buildGrayscaleFast240x240Odometer(data source.ClockData, pol source.Policy, ctx style.StyleContext, d styleDef) style.ViewData {
	return odometerBuild(data, pol, ctx, d)
}
