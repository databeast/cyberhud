package styles

import (
	"github.com/databeast/cyberhud/display/border"
	"github.com/databeast/cyberhud/display/style"
)

// Ticker style declarations.
//
// Entries here are data declarations over the shared layouts in core.go:
// zero Params selects the fast/shared body, Params{Slow:true} selects the
// slow-refresh body, and Params{BuildFn: ...} attaches a bespoke layout.

var TickerMonoSlow122x250Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 122, H: 250},
	p:  Params{Slow: true},
}

var TickerMonoSlow176x264Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 176, H: 264},
	p:  Params{Slow: true},
}

var TickerMonoSlow200x200Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 200, H: 200},
	p:  Params{Slow: true},
}

var TickerMonoSlow212x104Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 212, H: 104},
	p:  Params{Slow: true},
}

var TickerMonoSlow296x128Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 296, H: 128},
	p:  Params{Slow: true},
}

var TickerMonoSlow400x300Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 400, H: 300},
	p:  Params{Slow: true},
}

var TickerMonoSlow480x800Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 480, H: 800},
	p:  Params{Slow: true},
}

var TickerMonoSlow104x212Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 104, H: 212},
	p:  Params{Slow: true},
}

var TickerMonoSlow250x122Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 250, H: 122},
	p:  Params{Slow: true},
}

var TickerMonoSlow128x296Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 296},
	p:  Params{Slow: true},
}

var TickerMonoSlow264x176Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 264, H: 176},
	p:  Params{Slow: true},
}

var TickerMonoSlow300x400Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 300, H: 400},
	p:  Params{Slow: true},
}

var TickerMonoFast128x32Style = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 32},
}

var TickerMonoFast128x64Style = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 64},
}

var TickerMonoFast128x128Style = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 128},
}

var TickerMonoFast32x128Style = def{
	id: style.ID{Cap: style.MonoFast, W: 32, H: 128},
}

var TickerMonoFast64x128Style = def{
	id: style.ID{Cap: style.MonoFast, W: 64, H: 128},
}

var TickerGrayscaleSlow122x250Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 122, H: 250},
	p:  Params{Slow: true},
}

var TickerGrayscaleSlow176x264Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 176, H: 264},
	p:  Params{Slow: true},
}

var TickerGrayscaleSlow200x200Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 200, H: 200},
	p:  Params{Slow: true},
}

var TickerGrayscaleSlow212x104Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 212, H: 104},
	p:  Params{Slow: true},
}

var TickerGrayscaleSlow296x128Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 296, H: 128},
	p:  Params{Slow: true},
}

var TickerGrayscaleSlow400x300Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 400, H: 300},
	p:  Params{Slow: true},
}

var TickerGrayscaleSlow480x800Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 480, H: 800},
	p:  Params{Slow: true},
}

var TickerGrayscaleSlow800x480Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 800, H: 480},
	p:  Params{Slow: true},
}

var TickerGrayscaleSlow104x212Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 104, H: 212},
	p:  Params{Slow: true},
}

var TickerGrayscaleSlow250x122Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 250, H: 122},
	p:  Params{Slow: true},
}

var TickerGrayscaleSlow128x296Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 296},
	p:  Params{Slow: true},
}

var TickerGrayscaleSlow264x176Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 264, H: 176},
	p:  Params{Slow: true},
}

var TickerGrayscaleSlow300x400Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 300, H: 400},
	p:  Params{Slow: true},
}

var TickerGrayscaleFast160x80Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 160, H: 80},
}

var TickerGrayscaleFast160x128Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 160, H: 128},
}

var TickerGrayscaleFast240x135Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 135},
}

var TickerGrayscaleFast240x240Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 240},
}

var TickerGrayscaleFast320x240Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 320, H: 240},
}

var TickerGrayscaleFast480x320Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 320},
}

var TickerGrayscaleFast800x480Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 800, H: 480},
}

var TickerGrayscaleFast80x160Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 80, H: 160},
}

var TickerGrayscaleFast128x160Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 160},
}

var TickerGrayscaleFast135x240Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 135, H: 240},
}

var TickerGrayscaleFast240x320Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 320},
}

var TickerGrayscaleFast320x480Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 320, H: 480},
}

var TickerGrayscaleFast480x800Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 800},
}

var TickerGrayscaleFast128x128Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 128},
}

var TickerColorSlow122x250Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 122, H: 250},
	p:  Params{Slow: true},
}

var TickerColorSlow176x264Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 176, H: 264},
	p:  Params{Slow: true},
}

var TickerColorSlow200x200Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 200, H: 200},
	p:  Params{Slow: true},
}

var TickerColorSlow212x104Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 212, H: 104},
	p:  Params{Slow: true},
}

var TickerColorSlow296x128Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 296, H: 128},
	p:  Params{Slow: true},
}

var TickerColorSlow400x300Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 400, H: 300},
	p:  Params{Slow: true},
}

var TickerColorSlow480x800Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 480, H: 800},
	p:  Params{Slow: true},
}

var TickerColorSlow800x480Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 800, H: 480},
	p:  Params{Slow: true},
}

var TickerColorSlow104x212Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 104, H: 212},
	p:  Params{Slow: true},
}

var TickerColorSlow250x122Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 250, H: 122},
	p:  Params{Slow: true},
}

var TickerColorSlow128x296Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 296},
	p:  Params{Slow: true},
}

var TickerColorSlow264x176Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 264, H: 176},
	p:  Params{Slow: true},
}

var TickerColorSlow300x400Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 300, H: 400},
	p:  Params{Slow: true},
}

var TickerColorFast128x128Style = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 128},
}

var TickerColorFast160x80Style = def{
	id: style.ID{Cap: style.ColorFast, W: 160, H: 80},
}

var TickerColorFast160x128Style = def{
	id: style.ID{Cap: style.ColorFast, W: 160, H: 128},
}

var TickerColorFast240x135Style = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 135},
}

var TickerColorFast240x240Style = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 240},
}

var TickerColorFast240x320Style = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 320},
}

var TickerColorFast320x240Style = def{
	id: style.ID{Cap: style.ColorFast, W: 320, H: 240},
}

var TickerColorFast320x480Style = def{
	id: style.ID{Cap: style.ColorFast, W: 320, H: 480},
}

var TickerColorFast480x320Style = def{
	id: style.ID{Cap: style.ColorFast, W: 480, H: 320},
}

var TickerColorFast480x800Style = def{
	id: style.ID{Cap: style.ColorFast, W: 480, H: 800},
}

var TickerColorFast800x480Style = def{
	id: style.ID{Cap: style.ColorFast, W: 800, H: 480},
}

var TickerColorFast80x160Style = def{
	id: style.ID{Cap: style.ColorFast, W: 80, H: 160},
}

var TickerColorFast128x160Style = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 160},
}

var TickerColorFast135x240Style = def{
	id: style.ID{Cap: style.ColorFast, W: 135, H: 240},
}

var MonoSlow800x480Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 800, H: 480},
	p:  Params{BuildFn: monoSlow800x480Build, Decor: border.On("sharp")},
}
