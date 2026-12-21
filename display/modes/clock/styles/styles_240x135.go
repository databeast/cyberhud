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
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 135},
}

var MonoSlow135x240Style = styleDef{
	id: style.ID{Cap: style.MonoSlow, W: 135, H: 240},
}

var GrayscaleSlow135x240Style = styleDef{
	id: style.ID{Cap: style.GrayscaleSlow, W: 135, H: 240},
}

var GrayscaleSlow240x135Style = styleDef{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 135},
}

var GrayscaleFast240x135Style = styleDef{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 135},
	p:  Params{Fast: true},
}

var GrayscaleFast135x240Style = styleDef{
	id: style.ID{Cap: style.GrayscaleFast, W: 135, H: 240},
	p:  Params{Fast: true},
}

var ColorSlow240x135Style = styleDef{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 135},
}

var ColorSlow135x240Style = styleDef{
	id: style.ID{Cap: style.ColorSlow, W: 135, H: 240},
}

var ColorMedium240x135Style = styleDef{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 135},
	p:  Params{Fast: true, Color: true},
}

var ColorMedium135x240Style = styleDef{
	id: style.ID{Cap: style.ColorFast, W: 135, H: 240},
	p:  Params{Fast: true, Color: true},
}

// ColorFast240x135OdometerStyle is the 240x135 clock on odometer wheels.
var ColorFast240x135OdometerStyle = styleDef{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 135, Sub: "odometer"},
	p:  Params{Fast: true, Color: true, Cadence: OdometerCadence, BuildFn: buildColorFast240x135Odometer},
}

func buildColorFast240x135Odometer(v source.View, ctx style.StyleContext, d styleDef) style.ViewData {
	return odometerBuild(v, ctx, d)
}

// GrayscaleFast240x135OdometerStyle is the 240x135 clock on odometer wheels.
var GrayscaleFast240x135OdometerStyle = styleDef{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 135, Sub: "odometer"},
	p:  Params{Fast: true, Cadence: OdometerCadence, BuildFn: buildGrayscaleFast240x135Odometer},
}

func buildGrayscaleFast240x135Odometer(v source.View, ctx style.StyleContext, d styleDef) style.ViewData {
	return odometerBuild(v, ctx, d)
}
