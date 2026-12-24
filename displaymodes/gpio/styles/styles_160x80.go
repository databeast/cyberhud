package styles

import "github.com/databeast/cyberhud/display/style"

// GPIO style declarations for this panel group.
//
// These are hand-tweakable declarations over the shared layouts in core.go.

var MonoSlow160x80Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 160, H: 80},
}

var MonoFast160x80Style = def{
	id: style.ID{Cap: style.MonoFast, W: 160, H: 80},
}

var GrayscaleSlow160x80Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 160, H: 80},
}

var GrayscaleFast160x80Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 160, H: 80},
}

var ColorSlow160x80Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 160, H: 80},
}

var ColorStyle160x80 = def{
	id: style.ID{Cap: style.ColorFast, W: 160, H: 80},
}

var MonoSlow80x160Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 80, H: 160},
}

var MonoFast80x160Style = def{
	id: style.ID{Cap: style.MonoFast, W: 80, H: 160},
}

var GrayscaleSlow80x160Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 80, H: 160},
}

var GrayscaleFast80x160Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 80, H: 160},
}

var ColorSlow80x160Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 80, H: 160},
}

var ColorFast80x160Style = def{
	id: style.ID{Cap: style.ColorFast, W: 80, H: 160},
}

// The "map" sub-style of each panel above: the header as a board map.
var (
	MonoSlow80x160MapStyle      = mapOf(MonoSlow80x160Style)
	MonoFast80x160MapStyle      = mapOf(MonoFast80x160Style)
	GrayscaleSlow80x160MapStyle = mapOf(GrayscaleSlow80x160Style)
	GrayscaleFast80x160MapStyle = mapOf(GrayscaleFast80x160Style)
	ColorSlow80x160MapStyle     = mapOf(ColorSlow80x160Style)
	ColorFast80x160MapStyle     = mapOf(ColorFast80x160Style)
	MonoSlow160x80MapStyle      = mapOf(MonoSlow160x80Style)
	MonoFast160x80MapStyle      = mapOf(MonoFast160x80Style)
	GrayscaleSlow160x80MapStyle = mapOf(GrayscaleSlow160x80Style)
	GrayscaleFast160x80MapStyle = mapOf(GrayscaleFast160x80Style)
	ColorSlow160x80MapStyle     = mapOf(ColorSlow160x80Style)
	ColorStyle160x80Map         = mapOf(ColorStyle160x80)
)

// The "buses" sub-style of each panel above: each bus in detail.
var (
	MonoSlow80x160BusesStyle      = busesOf(MonoSlow80x160Style)
	MonoFast80x160BusesStyle      = busesOf(MonoFast80x160Style)
	GrayscaleSlow80x160BusesStyle = busesOf(GrayscaleSlow80x160Style)
	GrayscaleFast80x160BusesStyle = busesOf(GrayscaleFast80x160Style)
	ColorSlow80x160BusesStyle     = busesOf(ColorSlow80x160Style)
	ColorFast80x160BusesStyle     = busesOf(ColorFast80x160Style)
	MonoSlow160x80BusesStyle      = busesOf(MonoSlow160x80Style)
	MonoFast160x80BusesStyle      = busesOf(MonoFast160x80Style)
	GrayscaleSlow160x80BusesStyle = busesOf(GrayscaleSlow160x80Style)
	GrayscaleFast160x80BusesStyle = busesOf(GrayscaleFast160x80Style)
	ColorSlow160x80BusesStyle     = busesOf(ColorSlow160x80Style)
	ColorStyle160x80Buses         = busesOf(ColorStyle160x80)
)

// The "panel" sub-style of each panel above: the display's own pins.
var (
	MonoSlow80x160PanelStyle      = panelOf(MonoSlow80x160Style)
	MonoFast80x160PanelStyle      = panelOf(MonoFast80x160Style)
	GrayscaleSlow80x160PanelStyle = panelOf(GrayscaleSlow80x160Style)
	GrayscaleFast80x160PanelStyle = panelOf(GrayscaleFast80x160Style)
	ColorSlow80x160PanelStyle     = panelOf(ColorSlow80x160Style)
	ColorFast80x160PanelStyle     = panelOf(ColorFast80x160Style)
	MonoSlow160x80PanelStyle      = panelOf(MonoSlow160x80Style)
	MonoFast160x80PanelStyle      = panelOf(MonoFast160x80Style)
	GrayscaleSlow160x80PanelStyle = panelOf(GrayscaleSlow160x80Style)
	GrayscaleFast160x80PanelStyle = panelOf(GrayscaleFast160x80Style)
	ColorSlow160x80PanelStyle     = panelOf(ColorSlow160x80Style)
	ColorStyle160x80Panel         = panelOf(ColorStyle160x80)
)
