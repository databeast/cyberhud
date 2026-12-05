package styles

import (
	"github.com/databeast/cyberhud/display/modes/clock/source"
	"github.com/databeast/cyberhud/display/style"
)

// Clock style declarations for 240x135 panels.
//
// Each entry is a hand-tweakable declaration over the core layouts in
// core.go: adjust its Params (font tier, row toggles, Fast/Color layout
// selection) or attach a bespoke BuildFn to tune the clock's look for
// this specific resolution and PPI.

var MonoSlow240x135Style = styleDef{
	name: "mono-slow-240x135",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 135, Capability: style.MonoSlow},
}

var MonoSlow135x240Style = styleDef{
	name: "mono-slow-135x240",
	reqs: style.SurfaceRequirements{MinWidth: 135, MinHeight: 240, Capability: style.MonoSlow},
}

var GrayscaleSlow135x240Style = styleDef{
	name: "grayscale-slow-135x240",
	reqs: style.SurfaceRequirements{MinWidth: 135, MinHeight: 240, Capability: style.GrayscaleSlow},
}

var GrayscaleSlow240x135Style = styleDef{
	name: "grayscale-slow-240x135",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 135, Capability: style.GrayscaleSlow},
}

var GrayscaleFast240x135Style = styleDef{
	name: "grayscale-fast-240x135",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 135, Capability: style.GrayscaleFast},
	p:    Params{Fast: true},
}

var GrayscaleFast135x240Style = styleDef{
	name: "grayscale-fast-135x240",
	reqs: style.SurfaceRequirements{MinWidth: 135, MinHeight: 240, Capability: style.GrayscaleFast},
	p:    Params{Fast: true},
}

var ColorSlow240x135Style = styleDef{
	name: "color-slow-240x135",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 135, Capability: style.ColorSlow},
}

var ColorSlow135x240Style = styleDef{
	name: "color-slow-135x240",
	reqs: style.SurfaceRequirements{MinWidth: 135, MinHeight: 240, Capability: style.ColorSlow},
}

var ColorMedium240x135Style = styleDef{
	name: "color-fast-240x135",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 135, Capability: style.ColorFast},
	p:    Params{Fast: true, Color: true},
}

var ColorMedium135x240Style = styleDef{
	name: "color-fast-135x240",
	reqs: style.SurfaceRequirements{MinWidth: 135, MinHeight: 240, Capability: style.ColorFast},
	p:    Params{Fast: true, Color: true},
}

// ColorFast240x135OdometerStyle is the 240x135 clock on odometer wheels.
var ColorFast240x135OdometerStyle = styleDef{
	name: "color-fast-240x135-odometer",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 135, Capability: style.ColorFast},
	p:    Params{Fast: true, Color: true, Cadence: OdometerCadence, BuildFn: buildColorFast240x135Odometer},
}

func buildColorFast240x135Odometer(data source.ClockData, pol source.Policy, ctx style.StyleContext, d styleDef) style.ViewData {
	return odometerBuild(data, pol, ctx, d)
}

// GrayscaleFast240x135OdometerStyle is the 240x135 clock on odometer wheels.
var GrayscaleFast240x135OdometerStyle = styleDef{
	name: "grayscale-fast-240x135-odometer",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 135, Capability: style.GrayscaleFast},
	p:    Params{Fast: true, Cadence: OdometerCadence, BuildFn: buildGrayscaleFast240x135Odometer},
}

func buildGrayscaleFast240x135Odometer(data source.ClockData, pol source.Policy, ctx style.StyleContext, d styleDef) style.ViewData {
	return odometerBuild(data, pol, ctx, d)
}
