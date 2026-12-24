package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// WiFi style declarations for 16x8 LED matrix panels (skeleton only).

var GrayscaleFast16x8Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 16, H: 8},
	p:  Params{Fast: true},
}
