package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// Clock style declarations for 128x128 panels.
//
// Each entry is a hand-tweakable declaration over the core layouts in
// core.go: adjust its Params (font tier, row toggles, Fast/Color layout
// selection) or attach a bespoke BuildFn to tune the clock's look for
// this specific resolution and PPI.

var MonoSlow128x128Style = styleDef{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 128},
}

var MonoSmall128x128Style = styleDef{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 128},
}

var GrayscaleSlow128x128Style = styleDef{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 128},
}

var GrayscaleFast128x128Style = styleDef{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 128},
	p:  Params{Fast: true},
}

var ColorSlow128x128Style = styleDef{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 128},
}

var ColorSmall128x128Style = styleDef{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 128},
	p:  Params{Fast: true, Color: true},
}
