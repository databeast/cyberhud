package source

import "github.com/databeast/cyberhud/display/surface/texteffect"

// Frame is the animated presentation of a [View] at one frame instant. Every
// value is final: a style only places it and reads no clock. The zero value is
// the settled frame, which is what a slow panel draws.
type Frame struct {
	// ChromeRetract is how far the corner brackets are pulled into the
	// corners: 1 before the entrance, 0 once shown.
	ChromeRetract texteffect.Progress
	// Unlit is the off phase of the shared blink: the critical glyph is
	// hidden and the pip being filled is hollow. The zero value is lit.
	Unlit bool
	// HeadlineSweep is the progress of a scanline pass over the headline,
	// played when it changes. 0 and 1 draw nothing.
	HeadlineSweep texteffect.Progress
	// PanelSweep is the progress of a full-panel scanline pass, played when a
	// new power event arrives. 0 and 1 draw nothing.
	PanelSweep texteffect.Progress
}
