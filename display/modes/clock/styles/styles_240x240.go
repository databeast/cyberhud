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
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 240},
}

var GrayscaleSlow240x240Style = styleDef{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 240},
}

var GrayscaleFast240x240Style = styleDef{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 240},
	p:  Params{Fast: true},
}

var ColorSlow240x240Style = styleDef{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 240},
}

var ColorMedium240x240Style = styleDef{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 240},
	p:  Params{Fast: true, Color: true},
}

// ColorFast240x240OdometerStyle is the 240x240 clock on odometer wheels.
var ColorFast240x240OdometerStyle = styleDef{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 240, Sub: "odometer"},
	p:  Params{Fast: true, Color: true, Cadence: OdometerCadence, BuildFn: buildColorFast240x240Odometer},
}

func buildColorFast240x240Odometer(v source.View, ctx style.StyleContext, d styleDef) style.ViewData {
	return odometerBuild(v, ctx, d)
}

// GrayscaleFast240x240OdometerStyle is the 240x240 clock on odometer wheels.
var GrayscaleFast240x240OdometerStyle = styleDef{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 240, Sub: "odometer"},
	p:  Params{Fast: true, Cadence: OdometerCadence, BuildFn: buildGrayscaleFast240x240Odometer},
}

func buildGrayscaleFast240x240Odometer(v source.View, ctx style.StyleContext, d styleDef) style.ViewData {
	return odometerBuild(v, ctx, d)
}
