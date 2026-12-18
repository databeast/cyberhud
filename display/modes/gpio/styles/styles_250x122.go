package styles

import "github.com/databeast/cyberhud/display/style"

// GPIO style declarations for this panel group.
//
// These are hand-tweakable declarations over the shared layouts in core.go.

var MonoFast122x250Style = def{
	id: style.ID{Cap: style.MonoFast, W: 122, H: 250},
}

var MonoFast250x122Style = def{
	id: style.ID{Cap: style.MonoFast, W: 250, H: 122},
}

var GrayscaleSlow122x250Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 122, H: 250},
}

var GrayscaleSlow250x122Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 250, H: 122},
}

var GrayscaleFast122x250Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 122, H: 250},
}

var GrayscaleFast250x122Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 250, H: 122},
}

var MonoSlow250x122Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 250, H: 122},
}

var MonoSlow122x250Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 122, H: 250},
}

var ColorSlow122x250Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 122, H: 250},
}

var ColorSlow250x122Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 250, H: 122},
}

var ColorFast122x250Style = def{
	id: style.ID{Cap: style.ColorFast, W: 122, H: 250},
}

var ColorFast250x122Style = def{
	id: style.ID{Cap: style.ColorFast, W: 250, H: 122},
}
