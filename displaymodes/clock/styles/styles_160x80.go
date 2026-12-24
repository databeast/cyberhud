package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// Clock style declarations for 160x80 panels.
//
// Each entry is a hand-tweakable declaration over the core layouts in
// core.go: adjust its Params (font tier, row toggles, Fast/Color layout
// selection) or attach a bespoke BuildFn to tune the clock's look for
// this specific resolution and PPI.

var MonoSlow160x80Style = styleDef{
	id: style.ID{Cap: style.MonoSlow, W: 160, H: 80},
}

var MonoSlow80x160Style = styleDef{
	id: style.ID{Cap: style.MonoSlow, W: 80, H: 160},
}

var GrayscaleSlow160x80Style = styleDef{
	id: style.ID{Cap: style.GrayscaleSlow, W: 160, H: 80},
}

var GrayscaleSlow80x160Style = styleDef{
	id: style.ID{Cap: style.GrayscaleSlow, W: 80, H: 160},
}

var GrayscaleFast160x80Style = styleDef{
	id: style.ID{Cap: style.GrayscaleFast, W: 160, H: 80},
	p:  Params{Fast: true},
}

var GrayscaleFast80x160Style = styleDef{
	id: style.ID{Cap: style.GrayscaleFast, W: 80, H: 160},
	p:  Params{Fast: true},
}

var ColorSlow160x80Style = styleDef{
	id: style.ID{Cap: style.ColorSlow, W: 160, H: 80},
}

var ColorSlow80x160Style = styleDef{
	id: style.ID{Cap: style.ColorSlow, W: 80, H: 160},
}

var ColorSmall160x80Style = styleDef{
	id: style.ID{Cap: style.ColorFast, W: 160, H: 80},
	p:  Params{Fast: true, Color: true},
}

// ColorSmall80x160Style targets the 80×160 (portrait) color TFT panel.
var ColorSmall80x160Style = styleDef{
	id: style.ID{Cap: style.ColorFast, W: 80, H: 160},
}
