package styles

import "github.com/databeast/cyberhud/display/style"

// GPIO control style declarations for 176x264 panels.

var MonoSlow176x264Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 176, H: 264},
}

var MonoFast176x264Style = def{
	id: style.ID{Cap: style.MonoFast, W: 176, H: 264},
}

var GrayscaleSlow176x264Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 176, H: 264},
}

var GrayscaleFast176x264Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 176, H: 264},
}

var ColorSlow176x264Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 176, H: 264},
}

var ColorFast176x264Style = def{
	id: style.ID{Cap: style.ColorFast, W: 176, H: 264},
}
