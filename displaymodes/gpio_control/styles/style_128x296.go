package styles

import "github.com/databeast/cyberhud/display/style"

// GPIO control style declarations for 128x296 panels.

var MonoSlow128x296Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 296},
}

var MonoFast128x296Style = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 296},
}

var GrayscaleSlow128x296Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 296},
}

var GrayscaleFast128x296Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 296},
}

var ColorSlow128x296Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 296},
}

var ColorFast128x296Style = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 296},
}
