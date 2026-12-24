package styles

import "github.com/databeast/cyberhud/display/style"

// GPIO control style declarations for 128x160 panels.

var MonoSlow128x160Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 160},
}

var MonoFast128x160Style = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 160},
}

var GrayscaleSlow128x160Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 160},
}

var GrayscaleFast128x160Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 160},
}

var ColorSlow128x160Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 160},
}

var ColorFast128x160Style = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 160},
}
