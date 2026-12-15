package styles

import "github.com/databeast/cyberhud/display/style"

// GPIO style declarations for this panel group.
//
// These are hand-tweakable declarations over the shared layouts in core.go.

var DetailStyle = def{
	name: "detail",
	// MinWidth 72 holds MinCharsPerLine 12 in the narrowest font (6px advance).
	reqs: style.SurfaceRequirements{MinWidth: 72, MinHeight: 32, PreferredWidth: 0, PreferredHeight: 0, Capability: style.MonoSlow, MinRows: 2, MinCharsPerLine: 12},
}
