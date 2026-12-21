package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// launchNeed is the text every launch style needs: two rows of eight
// characters.
var launchNeed = style.TextNeed{Rows: 2, Chars: 8}

// stamp builds a launch style declaration for one panel: its identity (whose
// name is the canonical "<capability>-WxH"), the two-row / eight-char floor,
// and the engine Params.
func stamp(w, h int, cap style.Capability, p Params) def {
	return def{id: style.ID{Cap: cap, W: w, H: h}, need: launchNeed, p: p}
}

func monoSlowStyle(w, h int) def      { return stamp(w, h, style.MonoSlow, Params{}) }
func grayscaleSlowStyle(w, h int) def { return stamp(w, h, style.GrayscaleSlow, Params{}) }
func colorSlowStyle(w, h int) def     { return stamp(w, h, style.ColorSlow, Params{Color: true}) }
func monoFastStyle(w, h int) def      { return stamp(w, h, style.MonoFast, Params{}) }
func grayscaleFastStyle(w, h int) def { return stamp(w, h, style.GrayscaleFast, Params{}) }
func colorFastStyle(w, h int) def     { return stamp(w, h, style.ColorFast, Params{Color: true}) }
