package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// Clock style declarations for 128x32 panels.
//
// Each entry is a hand-tweakable declaration over the core layouts in
// core.go: adjust its Params (font tier, row toggles, Fast/Color layout
// selection) or attach a bespoke BuildFn to tune the clock's look for
// this specific resolution and PPI.

var MonoSlow128x32Style = styleDef{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 32},
}

var MonoSlow32x128Style = styleDef{
	id: style.ID{Cap: style.MonoSlow, W: 32, H: 128},
}

var MonoSmall128x32Style = styleDef{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 32},
}

var MonoSmall32x128Style = styleDef{
	id: style.ID{Cap: style.MonoFast, W: 32, H: 128},
}

var GrayscaleSlow128x32Style = styleDef{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 32},
}

var GrayscaleSlow32x128Style = styleDef{
	id: style.ID{Cap: style.GrayscaleSlow, W: 32, H: 128},
}

var ColorSlow128x32Style = styleDef{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 32},
}

var ColorSlow32x128Style = styleDef{
	id: style.ID{Cap: style.ColorSlow, W: 32, H: 128},
}
