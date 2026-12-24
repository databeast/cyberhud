package styles

import "github.com/databeast/cyberhud/display/style"

// GPIO control style declarations for 300x400 panels.

var MonoSlow300x400Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 300, H: 400},
}

var MonoFast300x400Style = def{
	id: style.ID{Cap: style.MonoFast, W: 300, H: 400},
}

var GrayscaleSlow300x400Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 300, H: 400},
}

var GrayscaleFast300x400Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 300, H: 400},
}

var ColorSlow300x400Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 300, H: 400},
}

var ColorFast300x400Style = def{
	id: style.ID{Cap: style.ColorFast, W: 300, H: 400},
}
