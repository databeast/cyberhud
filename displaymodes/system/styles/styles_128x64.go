package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// System style declarations for 128x64 panels (landscape).
// Variant set: skeleton (adaptiveBuild) + default, compact.

var MonoFast128x64Style = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 64},
}

var MonoFast128x64DefaultStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 64, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var MonoFast128x64CompactStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 64, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var GrayscaleSlow128x64Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 64},
}

var GrayscaleSlow128x64DefaultStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 64, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var GrayscaleSlow128x64CompactStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 64, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var GrayscaleFast128x64Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 64},
}

var ColorSlow128x64Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 64},
}

var ColorSlow128x64DefaultStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 64, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var ColorSlow128x64CompactStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 64, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}
