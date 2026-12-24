package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// Declarations for the 128x64 grayscale panel and the LED matrices. They set
// no Params, so they use the shared fast layout.

var TickerGrayscaleFast128x64Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 64},
}

var TickerGrayscaleFast15x7Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 15, H: 7},
}

var TickerGrayscaleFast16x8Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 16, H: 8},
}

var TickerColorFast13x9Style = def{
	id: style.ID{Cap: style.ColorFast, W: 13, H: 9},
}
