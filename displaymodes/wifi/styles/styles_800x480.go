package styles

import "github.com/databeast/cyberhud/display/style"

// WiFi style declarations for 800x480 panels.

var MonoSlow800x480Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 800, H: 480},
}

var MonoFast800x480Style = def{
	id: style.ID{Cap: style.MonoFast, W: 800, H: 480},
	p:  Params{Fast: true},
}

var GrayscaleSlow800x480Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 800, H: 480},
}

var GrayscaleFast800x480Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 800, H: 480},
	p:  Params{Fast: true},
}

var ColorSlow800x480Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 800, H: 480},
}

var ColorFast800x480Style = def{
	id: style.ID{Cap: style.ColorFast, W: 800, H: 480},
	p:  Params{Fast: true, Color: true},
}

// Portrait variant: 480x800

var MonoSlow480x800Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 480, H: 800},
}

var MonoFast480x800Style = def{
	id: style.ID{Cap: style.MonoFast, W: 480, H: 800},
	p:  Params{Fast: true},
}

var GrayscaleSlow480x800Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 480, H: 800},
}

var GrayscaleFast480x800Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 800},
	p:  Params{Fast: true},
}

var ColorSlow480x800Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 480, H: 800},
}

var ColorFast480x800Style = def{
	id: style.ID{Cap: style.ColorFast, W: 480, H: 800},
	p:  Params{Fast: true, Color: true},
}
