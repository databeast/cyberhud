package styles

import "github.com/databeast/cyberhud/display/style"

// GPIO control style declarations for 212x104 panels.

var MonoSlow212x104Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 212, H: 104},
}

var MonoFast212x104Style = def{
	id: style.ID{Cap: style.MonoFast, W: 212, H: 104},
}

var GrayscaleSlow212x104Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 212, H: 104},
}

var GrayscaleFast212x104Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 212, H: 104},
}

var ColorSlow212x104Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 212, H: 104},
}

var ColorFast212x104Style = def{
	id: style.ID{Cap: style.ColorFast, W: 212, H: 104},
}
