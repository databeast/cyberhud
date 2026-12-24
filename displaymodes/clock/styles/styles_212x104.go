package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// Clock style declarations for 212x104 panels.
//
// Each entry is a hand-tweakable declaration over the core layouts in
// core.go: adjust its Params (font tier, row toggles, Fast/Color layout
// selection) or attach a bespoke BuildFn to tune the clock's look for
// this specific resolution and PPI.

var GrayscaleSlow212x104Style = styleDef{
	id: style.ID{Cap: style.GrayscaleSlow, W: 212, H: 104},
}

var GrayscaleSlow104x212Style = styleDef{
	id: style.ID{Cap: style.GrayscaleSlow, W: 104, H: 212},
}

var ColorSlow212x104Style = styleDef{
	id: style.ID{Cap: style.ColorSlow, W: 212, H: 104},
}

var ColorSlow104x212Style = styleDef{
	id: style.ID{Cap: style.ColorSlow, W: 104, H: 212},
}
