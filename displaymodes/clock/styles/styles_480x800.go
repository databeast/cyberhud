package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// Clock style declarations for 480x800 (portrait) panels.
//
// Each entry is a hand-tweakable declaration over the core layouts in
// core.go: adjust its Params (font tier, row toggles, Fast/Color layout
// selection) or attach a bespoke BuildFn to tune the clock's look for
// this specific resolution and PPI.

var GrayscaleSlow480x800Style = styleDef{
	id: style.ID{Cap: style.GrayscaleSlow, W: 480, H: 800},
}

var GrayscaleFast480x800Style = styleDef{
	id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 800},
	p:  Params{Fast: true},
}

var ColorSlow480x800Style = styleDef{
	id: style.ID{Cap: style.ColorSlow, W: 480, H: 800},
}

var ColorLarge480x800Style = styleDef{
	id: style.ID{Cap: style.ColorFast, W: 480, H: 800},
}
