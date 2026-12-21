package styles

import "github.com/databeast/cyberhud/display/style"

// GPIO style declarations for this panel group.
//
// These are hand-tweakable declarations over the shared layouts in core.go.

var MonoSlow320x240Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 320, H: 240},
}

var MonoSlow240x320Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 320},
}

var MonoFast320x240Style = def{
	id: style.ID{Cap: style.MonoFast, W: 320, H: 240},
}

var MonoFast240x320Style = def{
	id: style.ID{Cap: style.MonoFast, W: 240, H: 320},
}

var GrayscaleSlow240x320Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 320},
}

var GrayscaleSlow320x240Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 320, H: 240},
}

var GrayscaleFast320x240Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 320, H: 240},
}

var GrayscaleFast240x320Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 320},
}

var ColorSlow240x320Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 320},
}

var ColorSlow320x240Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 320, H: 240},
}

var ColorStyle320x240 = def{
	id: style.ID{Cap: style.ColorFast, W: 320, H: 240},
}

var ColorStyle240x320 = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 320},
}
