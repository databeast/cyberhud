package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// System style declarations for 240x135 panels (landscape).
// Variant set: skeleton (adaptiveBuild) + default, compact.

var MonoSlow240x135Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 135},
}

var MonoSlow240x135DefaultStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 135, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var MonoSlow240x135CompactStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 135, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var GrayscaleSlow240x135Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 135},
}

var GrayscaleSlow240x135DefaultStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 135, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var GrayscaleSlow240x135CompactStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 135, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var GrayscaleFast240x135Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 135},
}

var GrayscaleFast240x135DefaultStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 135, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var GrayscaleFast240x135CompactStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 135, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var ColorSlow240x135Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 135},
}

var ColorSlow240x135DefaultStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 135, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var ColorSlow240x135CompactStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 135, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var ColorFast240x135Style = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 135},
}

var ColorFast240x135DefaultStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 135, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var ColorFast240x135CompactStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 135, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}
