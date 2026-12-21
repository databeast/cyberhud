package source

import "image/color"

// View is what a systemd style draws: the resolved animation frame and the
// colors and decoration the mode chose for it from its policy. A style never
// sees the policy itself.
type View struct {
	Frame Frame
	// Accent is the in-progress accent: the active rung, the pips, the
	// brackets.
	Accent color.RGBA
	// CompleteAccent is the boot-complete color of the footer and pips.
	CompleteAccent color.RGBA
	// Brackets draws the corner brackets (the policy's brackets effect).
	Brackets bool
}
