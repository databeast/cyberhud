package styles

import (
	"github.com/databeast/cyberhud/display/modes/gauges/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
)

// Gauges style declarations for 480x800 panels (portrait).

var GrayscaleSlow480x800Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 480, H: 800},
	p:  Params{LabelTier: tiercatalog.TierLarge, BuildFn: buildGrayscaleSlow480x800},
}

func buildGrayscaleSlow480x800(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return gaugeBuild(v, ctx, d.p)
}

var GrayscaleFast480x800Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 800},
	p:  Params{LabelTier: tiercatalog.TierLarge, BuildFn: buildGrayscaleFast480x800},
}

func buildGrayscaleFast480x800(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return gaugeBuild(v, ctx, d.p)
}

var ColorSlow480x800Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 480, H: 800},
	p:  Params{LabelTier: tiercatalog.TierLarge, BuildFn: buildColorSlow480x800},
}

func buildColorSlow480x800(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return gaugeBuild(v, ctx, d.p)
}

var ColorFast480x800Style = def{
	id: style.ID{Cap: style.ColorFast, W: 480, H: 800},
	p:  Params{LabelTier: tiercatalog.TierLarge, BuildFn: buildColorFast480x800},
}

func buildColorFast480x800(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return gaugeBuild(v, ctx, d.p)
}
