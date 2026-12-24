package styles

import "github.com/databeast/cyberhud/display/style"

// GPIO control style declarations for 480x800 panels.

var MonoSlow480x800Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 480, H: 800},
}

var MonoFast480x800Style = def{
	id: style.ID{Cap: style.MonoFast, W: 480, H: 800},
}

var GrayscaleSlow480x800Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 480, H: 800},
}

var GrayscaleFast480x800Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 800},
}

var ColorSlow480x800Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 480, H: 800},
}

var ColorFast480x800Style = def{
	id: style.ID{Cap: style.ColorFast, W: 480, H: 800},
}
