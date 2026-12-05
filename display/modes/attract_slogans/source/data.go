package source

import "github.com/databeast/cyberhud/display/surface/texteffect"

// Snapshot is everything a style draws from: the resolved animation frame.
// The slogans mode has no live data, so the frame is the whole snapshot.
type Snapshot struct {
	Frame Frame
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

	// Fade is how far the whole slogan has faded (dissolve, neon stutter).
	Fade texteffect.Fade
	// Tear is how strongly the signal tears, 0..1; TearSeed picks the tear's
	// pattern and changes as the tear jumps.
	Tear     float64
	TearSeed uint32
	// Chroma is extra colour fringing, 0..1, on top of the resting fringe.
	Chroma float64
	// Glow is the phosphor halo's strength, 0..1.
	Glow float64
	// Collapse is a CRT power-off, 0 (picture whole) to 1 (dark). Running it
	// backward is the tube warming up.
	Collapse texteffect.Progress
	// Scan is a beam's progress down the slogan, and ScanMode what it does.
	Scan     texteffect.Progress
	ScanMode ScanMode
	// Scroll is how far through its time on screen the slogan is, 0..1. A
	// panel too small to show the slogan whole scrolls it past at this rate.
	Scroll texteffect.Progress
}
