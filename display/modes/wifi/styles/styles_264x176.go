package styles

import "github.com/databeast/cyberhud/display/style"

// WiFi style declarations for 264x176 panels.

var MonoSlow264x176Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 264, H: 176},
}

var MonoFast264x176Style = def{
	id: style.ID{Cap: style.MonoFast, W: 264, H: 176},
	p:  Params{Fast: true},
}

var GrayscaleSlow264x176Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 264, H: 176},
}

var GrayscaleFast264x176Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 264, H: 176},
	p:  Params{Fast: true},
}

var ColorSlow264x176Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 264, H: 176},
}

var ColorFast264x176Style = def{
	id: style.ID{Cap: style.ColorFast, W: 264, H: 176},
	p:  Params{Fast: true, Color: true},
}
