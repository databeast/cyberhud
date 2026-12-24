package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// WiFi style declarations for 15x7 LED matrix panels (skeleton only).

var GrayscaleFast15x7Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 15, H: 7},
	p:  Params{Fast: true},
}
