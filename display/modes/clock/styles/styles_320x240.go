package styles

import (
	"github.com/databeast/cyberhud/display/modes/clock/source"
	"github.com/databeast/cyberhud/display/style"
)

// Clock style declarations for 320x240 panels.
//
// Each entry is a hand-tweakable declaration over the core layouts in
// core.go: adjust its Params (font tier, row toggles, Fast/Color layout
// selection) or attach a bespoke BuildFn to tune the clock's look for
// this specific resolution and PPI.

var MonoSlow320x240Style = styleDef{
	name: "mono-slow-320x240",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 240, Capability: style.MonoSlow},
}

var MonoSlow240x320Style = styleDef{
	name: "mono-slow-240x320",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 320, Capability: style.MonoSlow},
}

var GrayscaleSlow320x240Style = styleDef{
	name: "grayscale-slow-320x240",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 240, Capability: style.GrayscaleSlow},
}

var GrayscaleSlow240x320Style = styleDef{
	name: "grayscale-slow-240x320",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 320, Capability: style.GrayscaleSlow},
}

var GrayscaleFast320x240Style = styleDef{
	name: "grayscale-fast-320x240",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 240, Capability: style.GrayscaleFast},
	p:    Params{Fast: true},
}

var GrayscaleFast240x320Style = styleDef{
	name: "grayscale-fast-240x320",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 320, Capability: style.GrayscaleFast},
	p:    Params{Fast: true},
}

var ColorSlow320x240Style = styleDef{
	name: "color-slow-320x240",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 240, Capability: style.ColorSlow},
}

var ColorSlow240x320Style = styleDef{
	name: "color-slow-240x320",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 320, Capability: style.ColorSlow},
}

var ColorMedium320x240Style = styleDef{
	name: "color-fast-320x240",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 240, Capability: style.ColorFast},
	p:    Params{Fast: true, Color: true},
}

var ColorMedium240x320Style = styleDef{
	name: "color-fast-240x320",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 320, Capability: style.ColorFast},
	p:    Params{Fast: true, Color: true},
}

// ColorFast320x240OdometerStyle is the 320x240 clock on odometer wheels.
var ColorFast320x240OdometerStyle = styleDef{
	name: "color-fast-320x240-odometer",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 240, Capability: style.ColorFast},
	p:    Params{Fast: true, Color: true, Cadence: OdometerCadence, BuildFn: buildColorFast320x240Odometer},
}

func buildColorFast320x240Odometer(data source.ClockData, pol source.Policy, ctx style.StyleContext, d styleDef) style.ViewData {
	return odometerBuild(data, pol, ctx, d)
}

// GrayscaleFast320x240OdometerStyle is the 320x240 clock on odometer wheels.
var GrayscaleFast320x240OdometerStyle = styleDef{
	name: "grayscale-fast-320x240-odometer",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 240, Capability: style.GrayscaleFast},
	p:    Params{Fast: true, Cadence: OdometerCadence, BuildFn: buildGrayscaleFast320x240Odometer},
}

func buildGrayscaleFast320x240Odometer(data source.ClockData, pol source.Policy, ctx style.StyleContext, d styleDef) style.ViewData {
	return odometerBuild(data, pol, ctx, d)
}
