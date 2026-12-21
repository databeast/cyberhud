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
	id: style.ID{Cap: style.MonoSlow, W: 320, H: 240},
}

var MonoSlow240x320Style = styleDef{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 320},
}

var GrayscaleSlow320x240Style = styleDef{
	id: style.ID{Cap: style.GrayscaleSlow, W: 320, H: 240},
}

var GrayscaleSlow240x320Style = styleDef{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 320},
}

var GrayscaleFast320x240Style = styleDef{
	id: style.ID{Cap: style.GrayscaleFast, W: 320, H: 240},
	p:  Params{Fast: true},
}

var GrayscaleFast240x320Style = styleDef{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 320},
	p:  Params{Fast: true},
}

var ColorSlow320x240Style = styleDef{
	id: style.ID{Cap: style.ColorSlow, W: 320, H: 240},
}

var ColorSlow240x320Style = styleDef{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 320},
}

var ColorMedium320x240Style = styleDef{
	id: style.ID{Cap: style.ColorFast, W: 320, H: 240},
	p:  Params{Fast: true, Color: true},
}

var ColorMedium240x320Style = styleDef{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 320},
	p:  Params{Fast: true, Color: true},
}

// ColorFast320x240OdometerStyle is the 320x240 clock on odometer wheels.
var ColorFast320x240OdometerStyle = styleDef{
	id: style.ID{Cap: style.ColorFast, W: 320, H: 240, Sub: "odometer"},
	p:  Params{Fast: true, Color: true, Cadence: OdometerCadence, BuildFn: buildColorFast320x240Odometer},
}

func buildColorFast320x240Odometer(v source.View, ctx style.StyleContext, d styleDef) style.ViewData {
	return odometerBuild(v, ctx, d)
}

// GrayscaleFast320x240OdometerStyle is the 320x240 clock on odometer wheels.
var GrayscaleFast320x240OdometerStyle = styleDef{
	id: style.ID{Cap: style.GrayscaleFast, W: 320, H: 240, Sub: "odometer"},
	p:  Params{Fast: true, Cadence: OdometerCadence, BuildFn: buildGrayscaleFast320x240Odometer},
}

func buildGrayscaleFast320x240Odometer(v source.View, ctx style.StyleContext, d styleDef) style.ViewData {
	return odometerBuild(v, ctx, d)
}
