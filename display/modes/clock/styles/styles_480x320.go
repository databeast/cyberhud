package styles

import (
	"github.com/databeast/cyberhud/display/modes/clock/source"
	"github.com/databeast/cyberhud/display/style"
)

// Clock style declarations for 480x320 panels.
//
// Each entry is a hand-tweakable declaration over the core layouts in
// core.go: adjust its Params (font tier, row toggles, Fast/Color layout
// selection) or attach a bespoke BuildFn to tune the clock's look for
// this specific resolution and PPI.

var MonoSlow480x320Style = styleDef{
	id: style.ID{Cap: style.MonoSlow, W: 480, H: 320},
}

var MonoSlow320x480Style = styleDef{
	id: style.ID{Cap: style.MonoSlow, W: 320, H: 480},
}

var GrayscaleSlow480x320Style = styleDef{
	id: style.ID{Cap: style.GrayscaleSlow, W: 480, H: 320},
}

var GrayscaleSlow320x480Style = styleDef{
	id: style.ID{Cap: style.GrayscaleSlow, W: 320, H: 480},
}

var GrayscaleFast480x320Style = styleDef{
	id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 320},
	p:  Params{Fast: true},
}

var GrayscaleFast320x480Style = styleDef{
	id: style.ID{Cap: style.GrayscaleFast, W: 320, H: 480},
	p:  Params{Fast: true},
}

var ColorSlow480x320Style = styleDef{
	id: style.ID{Cap: style.ColorSlow, W: 480, H: 320},
}

var ColorSlow320x480Style = styleDef{
	id: style.ID{Cap: style.ColorSlow, W: 320, H: 480},
}

var ColorLarge480x320Style = styleDef{
	id: style.ID{Cap: style.ColorFast, W: 480, H: 320},
	p:  Params{Fast: true, Color: true},
}

var ColorLarge320x480Style = styleDef{
	id: style.ID{Cap: style.ColorFast, W: 320, H: 480},
	p:  Params{Fast: true, Color: true},
}

// ColorFast480x320OdometerStyle is the 480x320 clock on odometer wheels.
var ColorFast480x320OdometerStyle = styleDef{
	id: style.ID{Cap: style.ColorFast, W: 480, H: 320, Sub: "odometer"},
	p:  Params{Fast: true, Color: true, Cadence: OdometerCadence, BuildFn: buildColorFast480x320Odometer},
}

func buildColorFast480x320Odometer(v source.View, ctx style.StyleContext, d styleDef) style.ViewData {
	return odometerBuild(v, ctx, d)
}

// GrayscaleFast480x320OdometerStyle is the 480x320 clock on odometer wheels.
var GrayscaleFast480x320OdometerStyle = styleDef{
	id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 320, Sub: "odometer"},
	p:  Params{Fast: true, Cadence: OdometerCadence, BuildFn: buildGrayscaleFast480x320Odometer},
}

func buildGrayscaleFast480x320Odometer(v source.View, ctx style.StyleContext, d styleDef) style.ViewData {
	return odometerBuild(v, ctx, d)
}
