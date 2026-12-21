package styles

import "github.com/databeast/cyberhud/display/style"

// GPIO style declarations for this panel group.
//
// These are hand-tweakable declarations over the shared layouts in core.go.

var MonoSlow128x32Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 32},
}

var MonoSlow32x128Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 32, H: 128},
}

var MonoStyle128x32 = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 32},
}

var MonoStyle32x128 = def{
	id: style.ID{Cap: style.MonoFast, W: 32, H: 128},
}

var GrayscaleSlow128x32Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 32},
}

var GrayscaleFast128x32Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 32},
}

var GrayscaleFast32x128Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 32, H: 128},
}

var ColorSlow128x32Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 32},
}

var ColorSlow32x128Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 32, H: 128},
}

var ColorFast128x32Style = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 32},
}

var ColorFast32x128Style = def{
	id: style.ID{Cap: style.ColorFast, W: 32, H: 128},
}
