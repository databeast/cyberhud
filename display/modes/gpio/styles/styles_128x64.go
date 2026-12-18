package styles

import "github.com/databeast/cyberhud/display/style"

// GPIO style declarations for this panel group.
//
// These are hand-tweakable declarations over the shared layouts in core.go.

var MonoSlow128x64Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 64},
}

var MonoSlow64x128Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 64, H: 128},
}

var MonoStyle128x64 = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 64},
}

var MonoStyle64x128 = def{
	id: style.ID{Cap: style.MonoFast, W: 64, H: 128},
}

var GrayscaleSlow128x64Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 64},
}

var GrayscaleSlow64x128Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 64, H: 128},
}

var GrayscaleFast128x64Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 64},
}

var GrayscaleFast64x128Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 64, H: 128},
}

var ColorSlow128x64Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 64},
}

var ColorSlow64x128Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 64, H: 128},
}

var ColorFast128x64Style = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 64},
}

var ColorFast64x128Style = def{
	id: style.ID{Cap: style.ColorFast, W: 64, H: 128},
}
