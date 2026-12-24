package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// Clock style declarations for 160x128 panels.
//
// Each entry is a hand-tweakable declaration over the core layouts in
// core.go: adjust its Params (font tier, row toggles, Fast/Color layout
// selection) or attach a bespoke BuildFn to tune the clock's look for
// this specific resolution and PPI.

var MonoSlow160x128Style = styleDef{
	id: style.ID{Cap: style.MonoSlow, W: 160, H: 128},
}

var MonoSlow128x160Style = styleDef{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 160},
}

var GrayscaleSlow128x160Style = styleDef{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 160},
}

var GrayscaleSlow160x128Style = styleDef{
	id: style.ID{Cap: style.GrayscaleSlow, W: 160, H: 128},
}

var GrayscaleFast160x128Style = styleDef{
	id: style.ID{Cap: style.GrayscaleFast, W: 160, H: 128},
}

var GrayscaleFast128x160Style = styleDef{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 160},
}

var ColorSlow160x128Style = styleDef{
	id: style.ID{Cap: style.ColorSlow, W: 160, H: 128},
}

var ColorSlow128x160Style = styleDef{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 160},
}

var ColorSmall160x128Style = styleDef{
	id: style.ID{Cap: style.ColorFast, W: 160, H: 128},
	p:  Params{Fast: true, Color: true},
}

var ColorSmall128x160Style = styleDef{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 160},
	p:  Params{Fast: true, Color: true},
}
