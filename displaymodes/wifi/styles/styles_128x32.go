package styles

import "github.com/databeast/cyberhud/display/style"

// WiFi style declarations for 128x32 panels.

var MonoSlow128x32Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 32},
}

var MonoFast128x32Style = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 32},
	p:  Params{Fast: true},
}

var GrayscaleSlow128x32Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 32},
}

var GrayscaleFast128x32Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 32},
	p:  Params{Fast: true},
}

var ColorSlow128x32Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 32},
}

var ColorFast128x32Style = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 32},
	p:  Params{Fast: true, Color: true},
}

// Portrait variant: 32x128

var MonoSlow32x128Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 32, H: 128},
}

var MonoFast32x128Style = def{
	id: style.ID{Cap: style.MonoFast, W: 32, H: 128},
	p:  Params{Fast: true},
}

var GrayscaleSlow32x128Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 32, H: 128},
}

var GrayscaleFast32x128Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 32, H: 128},
	p:  Params{Fast: true},
}

var ColorSlow32x128Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 32, H: 128},
}

var ColorFast32x128Style = def{
	id: style.ID{Cap: style.ColorFast, W: 32, H: 128},
	p:  Params{Fast: true, Color: true},
}
