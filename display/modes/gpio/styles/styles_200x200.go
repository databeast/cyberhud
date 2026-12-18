package styles

import "github.com/databeast/cyberhud/display/style"

// GPIO style declarations for this panel group.
//
// These are hand-tweakable declarations over the shared layouts in core.go.

var MonoFast200x200Style = def{
	id: style.ID{Cap: style.MonoFast, W: 200, H: 200},
}

var GrayscaleSlow200x200Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 200, H: 200},
}

var GrayscaleFast200x200Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 200, H: 200},
}

var MonoSlow200x200Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 200, H: 200},
}

var ColorSlow200x200Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 200, H: 200},
}

var ColorFast200x200Style = def{
	id: style.ID{Cap: style.ColorFast, W: 200, H: 200},
}
