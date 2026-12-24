package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// Clock style declarations for 200x200 panels.
//
// Each entry is a hand-tweakable declaration over the core layouts in
// core.go: adjust its Params (font tier, row toggles, Fast/Color layout
// selection) or attach a bespoke BuildFn to tune the clock's look for
// this specific resolution and PPI.

var MonoSlow200x200Style = styleDef{
	id: style.ID{Cap: style.MonoSlow, W: 200, H: 200},
}

var GrayscaleSlow200x200Style = styleDef{
	id: style.ID{Cap: style.GrayscaleSlow, W: 200, H: 200},
}

var ColorSlow200x200Style = styleDef{
	id: style.ID{Cap: style.ColorSlow, W: 200, H: 200},
}
