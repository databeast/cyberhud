package styles

import "github.com/databeast/cyberhud/display/style"

// WiFi style declarations for 800x600 panels.

var MonoSlow800x600Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 800, H: 600},
}

var MonoFast800x600Style = def{
	id: style.ID{Cap: style.MonoFast, W: 800, H: 600},
	p:  Params{Fast: true},
}

var GrayscaleSlow800x600Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 800, H: 600},
}

var GrayscaleFast800x600Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 800, H: 600},
	p:  Params{Fast: true},
}

var ColorSlow800x600Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 800, H: 600},
}

var ColorFast800x600Style = def{
	id: style.ID{Cap: style.ColorFast, W: 800, H: 600},
	p:  Params{Fast: true, Color: true},
}
