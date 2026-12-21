package styles

import "github.com/databeast/cyberhud/display/style"

// GPIO control style declarations for 320x240 panels.

var MonoSlow320x240Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 320, H: 240},
}

var MonoFast320x240Style = def{
	id: style.ID{Cap: style.MonoFast, W: 320, H: 240},
}

var GrayscaleSlow320x240Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 320, H: 240},
}

var GrayscaleFast320x240Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 320, H: 240},
}

var ColorSlow320x240Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 320, H: 240},
}

var ColorFast320x240Style = def{
	id: style.ID{Cap: style.ColorFast, W: 320, H: 240},
}
