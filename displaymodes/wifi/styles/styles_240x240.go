package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// WiFi style declarations for 240x240 panels.
//
// Each entry is a hand-tweakable declaration over the core dispatcher in
// core.go: adjust Params to select shared layouts or attach a bespoke BuildFn.

var ColorSlow240x240Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 240},
}

var GrayscaleSlow240x240Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 240},
}

var MonoSlow240x240Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 240},
	p:  Params{MonoSlow: true},
}

var MonoFast240x240Style = def{
	id: style.ID{Cap: style.MonoFast, W: 240, H: 240},
	p:  Params{Fast: true},
}

var GrayscaleFast240x240Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 240},
	p:  Params{Fast: true},
}

var Color240x240Style = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 240},
	p:  Params{Fast: true, Color: true},
}
