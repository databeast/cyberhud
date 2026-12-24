package styles

import "github.com/databeast/cyberhud/display/style"

// WiFi style declarations for 296x128 panels.

var MonoSlow296x128Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 296, H: 128},
}

var MonoFast296x128Style = def{
	id: style.ID{Cap: style.MonoFast, W: 296, H: 128},
	p:  Params{Fast: true},
}

var GrayscaleSlow296x128Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 296, H: 128},
}

var GrayscaleFast296x128Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 296, H: 128},
	p:  Params{Fast: true},
}

var ColorSlow296x128Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 296, H: 128},
}

var ColorFast296x128Style = def{
	id: style.ID{Cap: style.ColorFast, W: 296, H: 128},
	p:  Params{Fast: true, Color: true},
}

// Portrait variant (128×296)

var MonoSlow128x296Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 296},
}

var MonoFast128x296Style = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 296},
	p:  Params{Fast: true},
}

var GrayscaleSlow128x296Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 296},
}

var GrayscaleFast128x296Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 296},
	p:  Params{Fast: true},
}

var ColorSlow128x296Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 296},
}

var ColorFast128x296Style = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 296},
	p:  Params{Fast: true, Color: true},
}
