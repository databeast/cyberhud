package source

import "github.com/databeast/cyberhud/display/surface/texteffect"

// Snapshot is everything a style draws from: the resolved frame of the show.
// The hacking mode has no live data, so the frame is the whole snapshot.
type Snapshot struct {
	Frame Frame
}

// Frame is one resolved frame of the show. The mode's animator fills in every
// animated value; a style only draws the scene it names and applies them.
//
// The zero values of the effect fields are "no effect".
type Frame struct {
	// Scene is the ID of the scene playing; empty means nothing to draw.
	Scene string
	// Cycle counts the scenes shown so far; it changes exactly when the scene does.
	Cycle int
	// Seed varies the scene's random choices from one showing to the next.
	Seed uint32
	// P is how far through its run the scene is, 0..1, and T the same in
	// seconds.
	P, T float64
	// Settled is the still frame of a slow panel: the scene's best moment,
	// no effects, nothing moves.
	Settled bool
	// Fade is how far the whole picture has faded (flicker, dissolve).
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
}
