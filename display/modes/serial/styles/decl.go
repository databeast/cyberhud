package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// serialNeed is the text every serial style needs: two rows of eight
// characters.
var serialNeed = style.TextNeed{Rows: 2, Chars: 8}

// stamp builds a serial style declaration: its identity (whose name is the
// canonical "<capability>-WxH"), the uniform two-row / eight-char floor every
// serial style shares, and the engine-selection Params.
//
// The per-resolution styles_WxH.go files call this so each cell stays a short,
// hand-editable one-liner whose Params are the thing worth tweaking.
func stamp(w, h int, cap style.Capability, p Params) def {
	return def{id: style.ID{Cap: cap, W: w, H: h}, need: serialNeed, p: p}
}

// Per-capability stamps. Slow classes use the e-paper-safe static panel
// (zero-value Params); fast classes use the live panel, with color panels also
// engaging the accent palette.
func monoSlowStyle(w, h int) def      { return stamp(w, h, style.MonoSlow, Params{}) }
func grayscaleSlowStyle(w, h int) def { return stamp(w, h, style.GrayscaleSlow, Params{}) }
func colorSlowStyle(w, h int) def     { return stamp(w, h, style.ColorSlow, Params{}) }
func monoFastStyle(w, h int) def      { return stamp(w, h, style.MonoFast, Params{Fast: true}) }
func grayscaleFastStyle(w, h int) def { return stamp(w, h, style.GrayscaleFast, Params{Fast: true}) }
func colorFastStyle(w, h int) def {
	return stamp(w, h, style.ColorFast, Params{Fast: true, Color: true})
}
