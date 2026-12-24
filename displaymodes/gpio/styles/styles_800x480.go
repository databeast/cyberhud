package styles

import "github.com/databeast/cyberhud/display/style"

// GPIO style declarations for this panel group.
//
// These are hand-tweakable declarations over the shared layouts in core.go.

var MonoFast800x480Style = def{
	id: style.ID{Cap: style.MonoFast, W: 800, H: 480},
}

var MonoFast480x800Style = def{
	id: style.ID{Cap: style.MonoFast, W: 480, H: 800},
}

var GrayscaleSlow480x800Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 480, H: 800},
}

var GrayscaleSlow800x480Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 800, H: 480},
}

var GrayscaleFast800x480Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 800, H: 480},
}

var GrayscaleFast480x800Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 800},
}

var MonoSlow800x480Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 800, H: 480},
}

var MonoSlow480x800Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 480, H: 800},
}

var ColorSlow480x800Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 480, H: 800},
}

var ColorSlow800x480Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 800, H: 480},
}

var ColorStyle800x480 = def{
	id: style.ID{Cap: style.ColorFast, W: 800, H: 480},
}

var ColorStyle480x800 = def{
	id: style.ID{Cap: style.ColorFast, W: 480, H: 800},
}

// The "buses" sub-style of each panel above: each bus in detail.
var (
	MonoFast800x480BusesStyle      = busesOf(MonoFast800x480Style)
	MonoFast480x800BusesStyle      = busesOf(MonoFast480x800Style)
	GrayscaleSlow480x800BusesStyle = busesOf(GrayscaleSlow480x800Style)
	GrayscaleSlow800x480BusesStyle = busesOf(GrayscaleSlow800x480Style)
	GrayscaleFast800x480BusesStyle = busesOf(GrayscaleFast800x480Style)
	GrayscaleFast480x800BusesStyle = busesOf(GrayscaleFast480x800Style)
	MonoSlow800x480BusesStyle      = busesOf(MonoSlow800x480Style)
	MonoSlow480x800BusesStyle      = busesOf(MonoSlow480x800Style)
	ColorSlow480x800BusesStyle     = busesOf(ColorSlow480x800Style)
	ColorSlow800x480BusesStyle     = busesOf(ColorSlow800x480Style)
	ColorStyle800x480Buses         = busesOf(ColorStyle800x480)
	ColorStyle480x800Buses         = busesOf(ColorStyle480x800)
)

// The "panel" sub-style of each panel above: the display's own pins.
var (
	MonoFast800x480PanelStyle      = panelOf(MonoFast800x480Style)
	MonoFast480x800PanelStyle      = panelOf(MonoFast480x800Style)
	GrayscaleSlow480x800PanelStyle = panelOf(GrayscaleSlow480x800Style)
	GrayscaleSlow800x480PanelStyle = panelOf(GrayscaleSlow800x480Style)
	GrayscaleFast800x480PanelStyle = panelOf(GrayscaleFast800x480Style)
	GrayscaleFast480x800PanelStyle = panelOf(GrayscaleFast480x800Style)
	MonoSlow800x480PanelStyle      = panelOf(MonoSlow800x480Style)
	MonoSlow480x800PanelStyle      = panelOf(MonoSlow480x800Style)
	ColorSlow480x800PanelStyle     = panelOf(ColorSlow480x800Style)
	ColorSlow800x480PanelStyle     = panelOf(ColorSlow800x480Style)
	ColorStyle800x480Panel         = panelOf(ColorStyle800x480)
	ColorStyle480x800Panel         = panelOf(ColorStyle480x800)
)
