package styles

import "github.com/databeast/cyberhud/display/style"

// GPIO style declarations for this panel group.
//
// These are hand-tweakable declarations over the shared layouts in core.go.

var MonoSlow240x240Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 240},
}

var MonoFast240x240Style = def{
	id: style.ID{Cap: style.MonoFast, W: 240, H: 240},
}

var GrayscaleSlow240x240Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 240},
}

var GrayscaleFast240x240Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 240},
}

var ColorSlow240x240Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 240},
}

var ColorStyle240x240 = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 240},
}
