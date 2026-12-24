package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// Clock style declarations for 296x128 panels.
//
// Each entry is a hand-tweakable declaration over the core layouts in
// core.go: adjust its Params (font tier, row toggles, Fast/Color layout
// selection) or attach a bespoke BuildFn to tune the clock's look for
// this specific resolution and PPI.

var GrayscaleSlow296x128Style = styleDef{
	id: style.ID{Cap: style.GrayscaleSlow, W: 296, H: 128},
}

var GrayscaleSlow128x296Style = styleDef{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 296},
}

var ColorSlow296x128Style = styleDef{
	id: style.ID{Cap: style.ColorSlow, W: 296, H: 128},
}

var ColorSlow128x296Style = styleDef{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 296},
}
