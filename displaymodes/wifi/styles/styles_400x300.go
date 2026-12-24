package styles

import "github.com/databeast/cyberhud/display/style"

// WiFi style declarations for 400x300 panels.

var MonoSlow400x300Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 400, H: 300},
}

var MonoFast400x300Style = def{
	id: style.ID{Cap: style.MonoFast, W: 400, H: 300},
	p:  Params{Fast: true},
}

var GrayscaleSlow400x300Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 400, H: 300},
}

var GrayscaleFast400x300Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 400, H: 300},
	p:  Params{Fast: true},
}

var ColorSlow400x300Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 400, H: 300},
}

var ColorFast400x300Style = def{
	id: style.ID{Cap: style.ColorFast, W: 400, H: 300},
	p:  Params{Fast: true, Color: true},
}
