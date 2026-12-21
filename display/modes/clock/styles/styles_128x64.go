package styles

import (
	"github.com/databeast/cyberhud/display/modes/clock/source"
	"github.com/databeast/cyberhud/display/style"
)

// Clock style declarations for 128x64 panels.
//
// Each entry is a hand-tweakable declaration over the core layouts in
// core.go: adjust its Params (font tier, row toggles, Fast/Color layout
// selection) or attach a bespoke BuildFn to tune the clock's look for
// this specific resolution and PPI.

var MonoSlow128x64Style = styleDef{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 64},
}

var MonoSlow64x128Style = styleDef{
	id: style.ID{Cap: style.MonoSlow, W: 64, H: 128},
}

var MonoSmall128x64Style = styleDef{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 64},
}

var MonoSmall64x128Style = styleDef{
	id: style.ID{Cap: style.MonoFast, W: 64, H: 128},
}

var GrayscaleSlow128x64Style = styleDef{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 64},
}

var GrayscaleFast128x64Style = styleDef{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 64},
	p:  Params{Fast: true},
}

var GrayscaleSlow64x128Style = styleDef{
	id: style.ID{Cap: style.GrayscaleSlow, W: 64, H: 128},
}

var ColorSlow128x64Style = styleDef{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 64},
}

var ColorSlow64x128Style = styleDef{
	id: style.ID{Cap: style.ColorSlow, W: 64, H: 128},
}

// MonoFast128x64OdometerStyle is the 128x64 clock on odometer wheels.
var MonoFast128x64OdometerStyle = styleDef{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 64, Sub: "odometer"},
	p:  Params{Cadence: OdometerCadence, BuildFn: buildMonoFast128x64Odometer},
}

func buildMonoFast128x64Odometer(v source.View, ctx style.StyleContext, d styleDef) style.ViewData {
	return odometerBuild(v, ctx, d)
}
