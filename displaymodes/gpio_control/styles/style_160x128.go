package styles

import "github.com/databeast/cyberhud/display/style"

// GPIO control style declarations for 160x128 panels.

var MonoSlow160x128Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 160, H: 128},
}

var MonoFast160x128Style = def{
	id: style.ID{Cap: style.MonoFast, W: 160, H: 128},
}

var GrayscaleSlow160x128Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 160, H: 128},
}

var GrayscaleFast160x128Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 160, H: 128},
}

var ColorSlow160x128Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 160, H: 128},
}

var ColorFast160x128Style = def{
	id: style.ID{Cap: style.ColorFast, W: 160, H: 128},
}
