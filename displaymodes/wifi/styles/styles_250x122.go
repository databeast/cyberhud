package styles

import "github.com/databeast/cyberhud/display/style"

// WiFi style declarations for 250x122 panels.

var MonoSlow250x122Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 250, H: 122},
}

var MonoFast250x122Style = def{
	id: style.ID{Cap: style.MonoFast, W: 250, H: 122},
	p:  Params{Fast: true},
}

var GrayscaleSlow250x122Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 250, H: 122},
}

var GrayscaleFast250x122Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 250, H: 122},
	p:  Params{Fast: true},
}

var ColorSlow250x122Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 250, H: 122},
}

var ColorFast250x122Style = def{
	id: style.ID{Cap: style.ColorFast, W: 250, H: 122},
	p:  Params{Fast: true, Color: true},
}
