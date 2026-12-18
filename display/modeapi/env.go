package modeapi

import (
	"github.com/databeast/cyberhud/display/frameclock"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// Env is what a region gives a mode it constructs: the region's own name,
// text hints and animation clock (Req 8.1). Two regions running the same mode
// each construct their own instance with their own Env.
type Env struct {
	Region string
	Hints  textlayout.TextHints
	Clock  *frameclock.Clock

	// Warnings are the hardware notices (pins the panel leaves unavailable)
	// that modes such as gpio and stemma show. The region leaves them empty;
	// the factory the daemon or the snapshot harness wires fills them.
	Warnings []string
}

// Factory constructs the mode registered as id for the region env describes.
// It returns false for an unknown mode.
type Factory func(id ModeID, env Env) (ModeInstance, bool)
