package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// WiFi style declarations for 128x64 panels.

var MonoSlow128x64Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 64},
}

var MonoFast128x64Style = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 64},
	p:  Params{Fast: true},
}

var GrayscaleSlow128x64Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 64},
}

var GrayscaleFast128x64Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 64},
	p:  Params{Fast: true},
}

var ColorSlow128x64Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 64},
}

var ColorFast128x64Style = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 64},
	p:  Params{Fast: true, Color: true},
}
