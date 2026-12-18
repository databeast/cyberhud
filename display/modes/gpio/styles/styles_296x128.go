package styles

import "github.com/databeast/cyberhud/display/style"

// GPIO style declarations for this panel group.
//
// These are hand-tweakable declarations over the shared layouts in core.go.

var MonoFast128x296Style = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 296},
}

var MonoFast296x128Style = def{
	id: style.ID{Cap: style.MonoFast, W: 296, H: 128},
}

var GrayscaleSlow128x296Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 296},
}

var GrayscaleSlow296x128Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 296, H: 128},
}

var GrayscaleFast128x296Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 296},
}

var GrayscaleFast296x128Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 296, H: 128},
}

var MonoSlow128x296Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 296},
}

var ColorSlow128x296Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 296},
}

var ColorSlow296x128Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 296, H: 128},
}

var ColorFast128x296Style = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 296},
}

var ColorFast296x128Style = def{
	id: style.ID{Cap: style.ColorFast, W: 296, H: 128},
}
