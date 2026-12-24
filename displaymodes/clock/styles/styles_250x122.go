package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// Clock style declarations for 250x122 panels.
//
// Each entry is a hand-tweakable declaration over the core layouts in
// core.go: adjust its Params (font tier, row toggles, Fast/Color layout
// selection) or attach a bespoke BuildFn to tune the clock's look for
// this specific resolution and PPI.

var GrayscaleSlow250x122Style = styleDef{
	id: style.ID{Cap: style.GrayscaleSlow, W: 250, H: 122},
}

var GrayscaleSlow122x250Style = styleDef{
	id: style.ID{Cap: style.GrayscaleSlow, W: 122, H: 250},
}

var ColorSlow250x122Style = styleDef{
	id: style.ID{Cap: style.ColorSlow, W: 250, H: 122},
}

var ColorSlow122x250Style = styleDef{
	id: style.ID{Cap: style.ColorSlow, W: 122, H: 250},
}
