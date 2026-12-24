package styles

import "github.com/databeast/cyberhud/display/style"

// GPIO style declarations for this panel group.
//
// These are hand-tweakable declarations over the shared layouts in core.go.

var MonoSlow160x128Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 160, H: 128},
}

var MonoSlow128x160Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 160},
}

var MonoFast160x128Style = def{
	id: style.ID{Cap: style.MonoFast, W: 160, H: 128},
}

var MonoFast128x160Style = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 160},
}

var GrayscaleSlow128x160Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 160},
}

var GrayscaleSlow160x128Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 160, H: 128},
}

var GrayscaleFast128x160Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 160},
}

var ColorSlow128x160Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 160},
}

var ColorSlow160x128Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 160, H: 128},
}

var ColorStyle160x128 = def{
	id: style.ID{Cap: style.ColorFast, W: 160, H: 128},
}

var ColorStyle128x160 = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 160},
}

// The "map" sub-style of each panel above: the header as a board map.
var (
	MonoSlow160x128MapStyle      = mapOf(MonoSlow160x128Style)
	MonoSlow128x160MapStyle      = mapOf(MonoSlow128x160Style)
	MonoFast160x128MapStyle      = mapOf(MonoFast160x128Style)
	MonoFast128x160MapStyle      = mapOf(MonoFast128x160Style)
	GrayscaleSlow128x160MapStyle = mapOf(GrayscaleSlow128x160Style)
	GrayscaleSlow160x128MapStyle = mapOf(GrayscaleSlow160x128Style)
	GrayscaleFast128x160MapStyle = mapOf(GrayscaleFast128x160Style)
	ColorSlow128x160MapStyle     = mapOf(ColorSlow128x160Style)
	ColorSlow160x128MapStyle     = mapOf(ColorSlow160x128Style)
	ColorStyle160x128Map         = mapOf(ColorStyle160x128)
	ColorStyle128x160Map         = mapOf(ColorStyle128x160)
)

// The "buses" sub-style of each panel above: each bus in detail.
var (
	MonoSlow160x128BusesStyle      = busesOf(MonoSlow160x128Style)
	MonoSlow128x160BusesStyle      = busesOf(MonoSlow128x160Style)
	MonoFast160x128BusesStyle      = busesOf(MonoFast160x128Style)
	MonoFast128x160BusesStyle      = busesOf(MonoFast128x160Style)
	GrayscaleSlow128x160BusesStyle = busesOf(GrayscaleSlow128x160Style)
	GrayscaleSlow160x128BusesStyle = busesOf(GrayscaleSlow160x128Style)
	GrayscaleFast128x160BusesStyle = busesOf(GrayscaleFast128x160Style)
	ColorSlow128x160BusesStyle     = busesOf(ColorSlow128x160Style)
	ColorSlow160x128BusesStyle     = busesOf(ColorSlow160x128Style)
	ColorStyle160x128Buses         = busesOf(ColorStyle160x128)
	ColorStyle128x160Buses         = busesOf(ColorStyle128x160)
)

// The "panel" sub-style of each panel above: the display's own pins.
var (
	MonoSlow160x128PanelStyle      = panelOf(MonoSlow160x128Style)
	MonoSlow128x160PanelStyle      = panelOf(MonoSlow128x160Style)
	MonoFast160x128PanelStyle      = panelOf(MonoFast160x128Style)
	MonoFast128x160PanelStyle      = panelOf(MonoFast128x160Style)
	GrayscaleSlow128x160PanelStyle = panelOf(GrayscaleSlow128x160Style)
	GrayscaleSlow160x128PanelStyle = panelOf(GrayscaleSlow160x128Style)
	GrayscaleFast128x160PanelStyle = panelOf(GrayscaleFast128x160Style)
	ColorSlow128x160PanelStyle     = panelOf(ColorSlow128x160Style)
	ColorSlow160x128PanelStyle     = panelOf(ColorSlow160x128Style)
	ColorStyle160x128Panel         = panelOf(ColorStyle160x128)
	ColorStyle128x160Panel         = panelOf(ColorStyle128x160)
)
