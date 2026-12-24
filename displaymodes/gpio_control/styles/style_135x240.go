package styles

import "github.com/databeast/cyberhud/display/style"

// GPIO control style declarations for 135x240 panels.

var MonoSlow135x240Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 135, H: 240},
}

var MonoFast135x240Style = def{
	id: style.ID{Cap: style.MonoFast, W: 135, H: 240},
}

var GrayscaleSlow135x240Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 135, H: 240},
}

var GrayscaleFast135x240Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 135, H: 240},
}

var ColorSlow135x240Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 135, H: 240},
}

var ColorFast135x240Style = def{
	id: style.ID{Cap: style.ColorFast, W: 135, H: 240},
}
