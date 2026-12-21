package styles

import "github.com/databeast/cyberhud/display/style"

// GPIO style declarations for this panel group.
//
// These are hand-tweakable declarations over the shared layouts in core.go.

var MonoSlow160x80Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 160, H: 80},
}

var MonoFast160x80Style = def{
	id: style.ID{Cap: style.MonoFast, W: 160, H: 80},
}

var GrayscaleSlow160x80Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 160, H: 80},
}

var GrayscaleFast160x80Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 160, H: 80},
}

var ColorSlow160x80Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 160, H: 80},
}

var ColorStyle160x80 = def{
	id: style.ID{Cap: style.ColorFast, W: 160, H: 80},
}
