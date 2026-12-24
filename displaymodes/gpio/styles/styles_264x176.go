package styles

import "github.com/databeast/cyberhud/display/style"

// GPIO style declarations for this panel group.
//
// These are hand-tweakable declarations over the shared layouts in core.go.

var MonoFast176x264Style = def{
	id: style.ID{Cap: style.MonoFast, W: 176, H: 264},
}

var MonoFast264x176Style = def{
	id: style.ID{Cap: style.MonoFast, W: 264, H: 176},
}

var GrayscaleSlow176x264Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 176, H: 264},
}

var GrayscaleSlow264x176Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 264, H: 176},
}

var GrayscaleFast176x264Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 176, H: 264},
}

var GrayscaleFast264x176Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 264, H: 176},
}

var MonoSlow264x176Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 264, H: 176},
}

var MonoSlow176x264Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 176, H: 264},
}

var ColorSlow176x264Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 176, H: 264},
}

var ColorSlow264x176Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 264, H: 176},
}

var ColorFast176x264Style = def{
	id: style.ID{Cap: style.ColorFast, W: 176, H: 264},
}

var ColorFast264x176Style = def{
	id: style.ID{Cap: style.ColorFast, W: 264, H: 176},
}

// The "map" sub-style of each panel above: the header as a board map.
var (
	MonoFast176x264MapStyle      = mapOf(MonoFast176x264Style)
	MonoFast264x176MapStyle      = mapOf(MonoFast264x176Style)
	GrayscaleSlow176x264MapStyle = mapOf(GrayscaleSlow176x264Style)
	GrayscaleSlow264x176MapStyle = mapOf(GrayscaleSlow264x176Style)
	GrayscaleFast176x264MapStyle = mapOf(GrayscaleFast176x264Style)
	GrayscaleFast264x176MapStyle = mapOf(GrayscaleFast264x176Style)
	MonoSlow264x176MapStyle      = mapOf(MonoSlow264x176Style)
	MonoSlow176x264MapStyle      = mapOf(MonoSlow176x264Style)
	ColorSlow176x264MapStyle     = mapOf(ColorSlow176x264Style)
	ColorSlow264x176MapStyle     = mapOf(ColorSlow264x176Style)
	ColorFast176x264MapStyle     = mapOf(ColorFast176x264Style)
	ColorFast264x176MapStyle     = mapOf(ColorFast264x176Style)
)

// The "buses" sub-style of each panel above: each bus in detail.
var (
	MonoFast176x264BusesStyle      = busesOf(MonoFast176x264Style)
	MonoFast264x176BusesStyle      = busesOf(MonoFast264x176Style)
	GrayscaleSlow176x264BusesStyle = busesOf(GrayscaleSlow176x264Style)
	GrayscaleSlow264x176BusesStyle = busesOf(GrayscaleSlow264x176Style)
	GrayscaleFast176x264BusesStyle = busesOf(GrayscaleFast176x264Style)
	GrayscaleFast264x176BusesStyle = busesOf(GrayscaleFast264x176Style)
	MonoSlow264x176BusesStyle      = busesOf(MonoSlow264x176Style)
	MonoSlow176x264BusesStyle      = busesOf(MonoSlow176x264Style)
	ColorSlow176x264BusesStyle     = busesOf(ColorSlow176x264Style)
	ColorSlow264x176BusesStyle     = busesOf(ColorSlow264x176Style)
	ColorFast176x264BusesStyle     = busesOf(ColorFast176x264Style)
	ColorFast264x176BusesStyle     = busesOf(ColorFast264x176Style)
)

// The "panel" sub-style of each panel above: the display's own pins.
var (
	MonoFast176x264PanelStyle      = panelOf(MonoFast176x264Style)
	MonoFast264x176PanelStyle      = panelOf(MonoFast264x176Style)
	GrayscaleSlow176x264PanelStyle = panelOf(GrayscaleSlow176x264Style)
	GrayscaleSlow264x176PanelStyle = panelOf(GrayscaleSlow264x176Style)
	GrayscaleFast176x264PanelStyle = panelOf(GrayscaleFast176x264Style)
	GrayscaleFast264x176PanelStyle = panelOf(GrayscaleFast264x176Style)
	MonoSlow264x176PanelStyle      = panelOf(MonoSlow264x176Style)
	MonoSlow176x264PanelStyle      = panelOf(MonoSlow176x264Style)
	ColorSlow176x264PanelStyle     = panelOf(ColorSlow176x264Style)
	ColorSlow264x176PanelStyle     = panelOf(ColorSlow264x176Style)
	ColorFast176x264PanelStyle     = panelOf(ColorFast176x264Style)
	ColorFast264x176PanelStyle     = panelOf(ColorFast264x176Style)
)
