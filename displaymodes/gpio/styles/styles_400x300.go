package styles

import "github.com/databeast/cyberhud/display/style"

// GPIO style declarations for this panel group.
//
// These are hand-tweakable declarations over the shared layouts in core.go.

var MonoFast300x400Style = def{
	id: style.ID{Cap: style.MonoFast, W: 300, H: 400},
}

var MonoFast400x300Style = def{
	id: style.ID{Cap: style.MonoFast, W: 400, H: 300},
}

var GrayscaleSlow300x400Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 300, H: 400},
}

var GrayscaleSlow400x300Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 400, H: 300},
}

var GrayscaleFast300x400Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 300, H: 400},
}

var GrayscaleFast400x300Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 400, H: 300},
}

var MonoSlow400x300Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 400, H: 300},
}

var MonoSlow296x128Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 296, H: 128},
}

var MonoSlow300x400Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 300, H: 400},
}

var ColorSlow300x400Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 300, H: 400},
}

var ColorSlow400x300Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 400, H: 300},
}

var ColorFast300x400Style = def{
	id: style.ID{Cap: style.ColorFast, W: 300, H: 400},
}

var ColorFast400x300Style = def{
	id: style.ID{Cap: style.ColorFast, W: 400, H: 300},
}

// The "buses" sub-style of each panel above (mono-slow-296x128's is declared
// in styles_296x128.go): each bus in detail.
var (
	MonoFast300x400BusesStyle      = busesOf(MonoFast300x400Style)
	MonoFast400x300BusesStyle      = busesOf(MonoFast400x300Style)
	GrayscaleSlow300x400BusesStyle = busesOf(GrayscaleSlow300x400Style)
	GrayscaleSlow400x300BusesStyle = busesOf(GrayscaleSlow400x300Style)
	GrayscaleFast300x400BusesStyle = busesOf(GrayscaleFast300x400Style)
	GrayscaleFast400x300BusesStyle = busesOf(GrayscaleFast400x300Style)
	MonoSlow400x300BusesStyle      = busesOf(MonoSlow400x300Style)
	MonoSlow300x400BusesStyle      = busesOf(MonoSlow300x400Style)
	ColorSlow300x400BusesStyle     = busesOf(ColorSlow300x400Style)
	ColorSlow400x300BusesStyle     = busesOf(ColorSlow400x300Style)
	ColorFast300x400BusesStyle     = busesOf(ColorFast300x400Style)
	ColorFast400x300BusesStyle     = busesOf(ColorFast400x300Style)
)

// The "panel" sub-style of each panel above (mono-slow-296x128's is declared
// in styles_296x128.go): the display's own pins.
var (
	MonoFast300x400PanelStyle      = panelOf(MonoFast300x400Style)
	MonoFast400x300PanelStyle      = panelOf(MonoFast400x300Style)
	GrayscaleSlow300x400PanelStyle = panelOf(GrayscaleSlow300x400Style)
	GrayscaleSlow400x300PanelStyle = panelOf(GrayscaleSlow400x300Style)
	GrayscaleFast300x400PanelStyle = panelOf(GrayscaleFast300x400Style)
	GrayscaleFast400x300PanelStyle = panelOf(GrayscaleFast400x300Style)
	MonoSlow400x300PanelStyle      = panelOf(MonoSlow400x300Style)
	MonoSlow300x400PanelStyle      = panelOf(MonoSlow300x400Style)
	ColorSlow300x400PanelStyle     = panelOf(ColorSlow300x400Style)
	ColorSlow400x300PanelStyle     = panelOf(ColorSlow400x300Style)
	ColorFast300x400PanelStyle     = panelOf(ColorFast300x400Style)
	ColorFast400x300PanelStyle     = panelOf(ColorFast400x300Style)
)
