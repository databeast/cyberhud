package source

import (
	kit "github.com/databeast/cyberhud/display/modes/attractkit"
	"github.com/databeast/cyberhud/display/surface/texteffect"
)

// View is everything a style draws from, resolved by the mode for this
// frame: the animation frame, the palette's name and the effect switches.
// The slogans mode has no live data, so this is the whole view.
type View struct {
	Frame   Frame
	Palette string
	Effects Effects
}

// ScanMode says what a scanning beam does to the slogan as it passes.
type ScanMode int

const (
	// ScanNone is no beam (the zero value).
	ScanNone ScanMode = iota
	// ScanReveal draws the slogan in behind a beam moving down.
	ScanReveal
	// ScanErase wipes the slogan out behind a beam moving down.
	ScanErase
)

// Frame is one resolved frame of the slogan show. The mode's animator fills in
// every animated value; a style only lays the text out and applies them.
//
// The zero values of the effect fields are "no effect", so a settled frame is
// just Final and Text with Glow 1 and Cursor -1.
type Frame struct {
	// Final is the slogan as it reads when fully shown. Styles lay out against
	// it, so the layout never moves while the text animates.
	Final string
	// Text is what is drawn this frame. It has Final's runes at the same
	// positions (a scramble swaps glyphs but never adds or removes them, and
	// keeps spaces and line breaks) or is a prefix of Final (typing), so it can
	// be sliced with the line breaks found for Final.
	Text string
	// Cycle counts the slogans shown so far; it changes exactly when the slogan does.
	Cycle int
	// Settled is the still frame of a slow panel: no effects, nothing moves.
	Settled bool

	// Cursor is the rune index in Final a block cursor sits on, or -1 for no
	// cursor. CursorLit is whether it is drawn this frame (it blinks).
	Cursor    int
	CursorLit bool

	// Signal is the transition and glitch state of the picture: the whole
	// slogan's fade (dissolve, neon stutter), tearing, extra colour fringing,
	// the phosphor halo's strength and the CRT collapse.
	kit.Signal
	// Scan is a beam's progress down the slogan, and ScanMode what it does.
	Scan     texteffect.Progress
	ScanMode ScanMode
	// Scroll is how far through its time on screen the slogan is, 0..1. A
	// panel too small to show the slogan whole scrolls it past at this rate.
	Scroll texteffect.Progress
}
