package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// Clock style declarations for 264x176 panels.
//
// Each entry is a hand-tweakable declaration over the core layouts in
// core.go: adjust its Params (font tier, row toggles, Fast/Color layout
// selection) or attach a bespoke BuildFn to tune the clock's look for
// this specific resolution and PPI.

var GrayscaleSlow264x176Style = styleDef{
	id: style.ID{Cap: style.GrayscaleSlow, W: 264, H: 176},
}

var GrayscaleSlow176x264Style = styleDef{
	id: style.ID{Cap: style.GrayscaleSlow, W: 176, H: 264},
}

var ColorSlow264x176Style = styleDef{
	id: style.ID{Cap: style.ColorSlow, W: 264, H: 176},
}

var ColorSlow176x264Style = styleDef{
	id: style.ID{Cap: style.ColorSlow, W: 176, H: 264},
}
