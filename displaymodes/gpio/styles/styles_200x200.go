package styles

import "github.com/databeast/cyberhud/display/style"

// GPIO style declarations for this panel group.
//
// These are hand-tweakable declarations over the shared layouts in core.go.

var MonoFast200x200Style = def{
	id: style.ID{Cap: style.MonoFast, W: 200, H: 200},
}

var GrayscaleSlow200x200Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 200, H: 200},
}

var GrayscaleFast200x200Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 200, H: 200},
}

var MonoSlow200x200Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 200, H: 200},
}

var ColorSlow200x200Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 200, H: 200},
}

var ColorFast200x200Style = def{
	id: style.ID{Cap: style.ColorFast, W: 200, H: 200},
}

// The "map" sub-style of each panel above: the header as a board map.
var (
	MonoFast200x200MapStyle      = mapOf(MonoFast200x200Style)
	GrayscaleSlow200x200MapStyle = mapOf(GrayscaleSlow200x200Style)
	GrayscaleFast200x200MapStyle = mapOf(GrayscaleFast200x200Style)
	MonoSlow200x200MapStyle      = mapOf(MonoSlow200x200Style)
	ColorSlow200x200MapStyle     = mapOf(ColorSlow200x200Style)
	ColorFast200x200MapStyle     = mapOf(ColorFast200x200Style)
)

// The "buses" sub-style of each panel above: each bus in detail.
var (
	MonoFast200x200BusesStyle      = busesOf(MonoFast200x200Style)
	GrayscaleSlow200x200BusesStyle = busesOf(GrayscaleSlow200x200Style)
	GrayscaleFast200x200BusesStyle = busesOf(GrayscaleFast200x200Style)
	MonoSlow200x200BusesStyle      = busesOf(MonoSlow200x200Style)
	ColorSlow200x200BusesStyle     = busesOf(ColorSlow200x200Style)
	ColorFast200x200BusesStyle     = busesOf(ColorFast200x200Style)
)

// The "panel" sub-style of each panel above: the display's own pins.
var (
	MonoFast200x200PanelStyle      = panelOf(MonoFast200x200Style)
	GrayscaleSlow200x200PanelStyle = panelOf(GrayscaleSlow200x200Style)
	GrayscaleFast200x200PanelStyle = panelOf(GrayscaleFast200x200Style)
	MonoSlow200x200PanelStyle      = panelOf(MonoSlow200x200Style)
	ColorSlow200x200PanelStyle     = panelOf(ColorSlow200x200Style)
	ColorFast200x200PanelStyle     = panelOf(ColorFast200x200Style)
)
