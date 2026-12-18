package styles

import "github.com/databeast/cyberhud/display/style"

// GPIO control style declarations for 128x32 panels.

var MonoSlow128x32Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 32},
}

var MonoFast128x32Style = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 32},
}

var GrayscaleSlow128x32Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 32},
}

var GrayscaleFast128x32Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 32},
}

var ColorSlow128x32Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 32},
}

var ColorFast128x32Style = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 32},
}
