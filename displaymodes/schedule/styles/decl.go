package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// scheduleNeed is the text every schedule style needs: one row of eight
// characters (the active-event title must fit).
var scheduleNeed = style.TextNeed{Rows: 1, Chars: 8}

// stamp builds a schedule style declaration: its identity (whose name is the
// canonical "<capability>-WxH"), the uniform one-row / eight-char floor, and
// the capability flag.
//
// Schedule has one layout (adaptiveBuild); these declarations exist only so the
// registry can pick the best-fitting capability/size cell for a given panel.
func stamp(w, h int, cap style.Capability, color bool) def {
	return def{id: style.ID{Cap: cap, W: w, H: h}, need: scheduleNeed, p: Params{Color: color}}
}

func monoSlowStyle(w, h int) def      { return stamp(w, h, style.MonoSlow, false) }
func monoFastStyle(w, h int) def      { return stamp(w, h, style.MonoFast, false) }
func grayscaleSlowStyle(w, h int) def { return stamp(w, h, style.GrayscaleSlow, false) }
func grayscaleFastStyle(w, h int) def { return stamp(w, h, style.GrayscaleFast, false) }
func colorSlowStyle(w, h int) def     { return stamp(w, h, style.ColorSlow, true) }
func colorFastStyle(w, h int) def     { return stamp(w, h, style.ColorFast, true) }
