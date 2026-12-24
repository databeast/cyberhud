package styles

import "github.com/databeast/cyberhud/display/style"

// GPIO style declarations for this panel group.
//
// These are hand-tweakable declarations over the shared layouts in core.go.

var MonoFast122x250Style = def{
	id: style.ID{Cap: style.MonoFast, W: 122, H: 250},
}

var MonoFast250x122Style = def{
	id: style.ID{Cap: style.MonoFast, W: 250, H: 122},
}

var GrayscaleSlow122x250Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 122, H: 250},
}

var GrayscaleSlow250x122Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 250, H: 122},
}

var GrayscaleFast122x250Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 122, H: 250},
}

var GrayscaleFast250x122Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 250, H: 122},
}

var MonoSlow250x122Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 250, H: 122},
}

var MonoSlow122x250Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 122, H: 250},
}

var ColorSlow122x250Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 122, H: 250},
}

var ColorSlow250x122Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 250, H: 122},
}

var ColorFast122x250Style = def{
	id: style.ID{Cap: style.ColorFast, W: 122, H: 250},
}

var ColorFast250x122Style = def{
	id: style.ID{Cap: style.ColorFast, W: 250, H: 122},
}

// The "map" sub-style of each panel above: the header as a board map.
var (
	MonoFast122x250MapStyle      = mapOf(MonoFast122x250Style)
	MonoFast250x122MapStyle      = mapOf(MonoFast250x122Style)
	GrayscaleSlow122x250MapStyle = mapOf(GrayscaleSlow122x250Style)
	GrayscaleSlow250x122MapStyle = mapOf(GrayscaleSlow250x122Style)
	GrayscaleFast122x250MapStyle = mapOf(GrayscaleFast122x250Style)
	GrayscaleFast250x122MapStyle = mapOf(GrayscaleFast250x122Style)
	MonoSlow250x122MapStyle      = mapOf(MonoSlow250x122Style)
	MonoSlow122x250MapStyle      = mapOf(MonoSlow122x250Style)
	ColorSlow122x250MapStyle     = mapOf(ColorSlow122x250Style)
	ColorSlow250x122MapStyle     = mapOf(ColorSlow250x122Style)
	ColorFast122x250MapStyle     = mapOf(ColorFast122x250Style)
	ColorFast250x122MapStyle     = mapOf(ColorFast250x122Style)
)

// The "buses" sub-style of each panel above: each bus in detail.
var (
	MonoFast122x250BusesStyle      = busesOf(MonoFast122x250Style)
	MonoFast250x122BusesStyle      = busesOf(MonoFast250x122Style)
	GrayscaleSlow122x250BusesStyle = busesOf(GrayscaleSlow122x250Style)
	GrayscaleSlow250x122BusesStyle = busesOf(GrayscaleSlow250x122Style)
	GrayscaleFast122x250BusesStyle = busesOf(GrayscaleFast122x250Style)
	GrayscaleFast250x122BusesStyle = busesOf(GrayscaleFast250x122Style)
	MonoSlow250x122BusesStyle      = busesOf(MonoSlow250x122Style)
	MonoSlow122x250BusesStyle      = busesOf(MonoSlow122x250Style)
	ColorSlow122x250BusesStyle     = busesOf(ColorSlow122x250Style)
	ColorSlow250x122BusesStyle     = busesOf(ColorSlow250x122Style)
	ColorFast122x250BusesStyle     = busesOf(ColorFast122x250Style)
	ColorFast250x122BusesStyle     = busesOf(ColorFast250x122Style)
)

// The "panel" sub-style of each panel above: the display's own pins.
var (
	MonoFast122x250PanelStyle      = panelOf(MonoFast122x250Style)
	MonoFast250x122PanelStyle      = panelOf(MonoFast250x122Style)
	GrayscaleSlow122x250PanelStyle = panelOf(GrayscaleSlow122x250Style)
	GrayscaleSlow250x122PanelStyle = panelOf(GrayscaleSlow250x122Style)
	GrayscaleFast122x250PanelStyle = panelOf(GrayscaleFast122x250Style)
	GrayscaleFast250x122PanelStyle = panelOf(GrayscaleFast250x122Style)
	MonoSlow250x122PanelStyle      = panelOf(MonoSlow250x122Style)
	MonoSlow122x250PanelStyle      = panelOf(MonoSlow122x250Style)
	ColorSlow122x250PanelStyle     = panelOf(ColorSlow122x250Style)
	ColorSlow250x122PanelStyle     = panelOf(ColorSlow250x122Style)
	ColorFast122x250PanelStyle     = panelOf(ColorFast122x250Style)
	ColorFast250x122PanelStyle     = panelOf(ColorFast250x122Style)
)
