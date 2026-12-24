package styles

import "github.com/databeast/cyberhud/display/style"

// WiFi style declarations for 480x320 panels.

var MonoSlow480x320Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 480, H: 320},
}

var MonoFast480x320Style = def{
	id: style.ID{Cap: style.MonoFast, W: 480, H: 320},
	p:  Params{Fast: true},
}

var GrayscaleSlow480x320Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 480, H: 320},
}

var GrayscaleFast480x320Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 320},
	p:  Params{Fast: true},
}

var ColorSlow480x320Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 480, H: 320},
}

var ColorFast480x320Style = def{
	id: style.ID{Cap: style.ColorFast, W: 480, H: 320},
	p:  Params{Fast: true, Color: true},
}

// Portrait variant: 320x480

var MonoSlow320x480Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 320, H: 480},
}

var MonoFast320x480Style = def{
	id: style.ID{Cap: style.MonoFast, W: 320, H: 480},
	p:  Params{Fast: true},
}

var GrayscaleSlow320x480Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 320, H: 480},
}

var GrayscaleFast320x480Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 320, H: 480},
	p:  Params{Fast: true},
}

var ColorSlow320x480Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 320, H: 480},
}

var ColorFast320x480Style = def{
	id: style.ID{Cap: style.ColorFast, W: 320, H: 480},
	p:  Params{Fast: true, Color: true},
}
