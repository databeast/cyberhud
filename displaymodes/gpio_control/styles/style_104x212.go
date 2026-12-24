package styles

import "github.com/databeast/cyberhud/display/style"

// GPIO control style declarations for 104x212 panels.

var MonoSlow104x212Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 104, H: 212},
}

var MonoFast104x212Style = def{
	id: style.ID{Cap: style.MonoFast, W: 104, H: 212},
}

var GrayscaleSlow104x212Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 104, H: 212},
}

var GrayscaleFast104x212Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 104, H: 212},
}

var ColorSlow104x212Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 104, H: 212},
}

var ColorFast104x212Style = def{
	id: style.ID{Cap: style.ColorFast, W: 104, H: 212},
}
