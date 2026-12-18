package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// Clock style declarations for 400x300 panels.
//
// Each entry is a hand-tweakable declaration over the core layouts in
// core.go: adjust its Params (font tier, row toggles, Fast/Color layout
// selection) or attach a bespoke BuildFn to tune the clock's look for
// this specific resolution and PPI.

var GrayscaleSlow400x300Style = styleDef{
	id: style.ID{Cap: style.GrayscaleSlow, W: 400, H: 300},
}

var GrayscaleSlow300x400Style = styleDef{
	id: style.ID{Cap: style.GrayscaleSlow, W: 300, H: 400},
}

var ColorSlow400x300Style = styleDef{
	id: style.ID{Cap: style.ColorSlow, W: 400, H: 300},
}

var ColorSlow300x400Style = styleDef{
	id: style.ID{Cap: style.ColorSlow, W: 300, H: 400},
}
