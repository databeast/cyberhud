package modeapi

import (
	"github.com/databeast/cyberhud/display/frameclock"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// Env is what a region gives a mode it constructs: the region's own name,
// text hints, animation clock and allowed modes. Two regions running the same mode
// each construct their own instance with their own Env.
type Env struct {
	Region string
	Hints  textlayout.TextHints
	Clock  *frameclock.Clock

	// Modes are the region's allowed mode IDs, in configured order; empty
	// means no restriction. A mode that lists other modes (the menu) offers
	// only these.
	Modes []string

	// Peers lists every region of the layout, this one included, in layout
	// order, as it is at the moment of the call: a layout replacement adds
	// and removes regions. Nil for a region outside a layout.
	Peers func() []RegionInfo

	// Sequence installs s as the region's sequencer, replacing any other. Nil
	// for a region outside a manager. See Sequencer.
	Sequence func(s Sequencer)

	// Warnings are the hardware notices (pins the panel leaves unavailable)
	// that modes such as gpio and stemma show. The region leaves them empty;
	// the factory the daemon or the snapshot harness wires fills them.
	Warnings []string
}

// RegionInfo is what a mode may know of a region of the layout: its name, the
// mode it shows, and the modes it allows (empty for no restriction).
type RegionInfo struct {
	Name  string
	Mode  ModeID
	Modes []string
}

// Allows reports whether the region may show mode.
func (ri RegionInfo) Allows(mode ModeID) bool {
	if len(ri.Modes) == 0 {
		return true
	}
	for _, m := range ri.Modes {
		if ModeID(m) == mode {
			return true
		}
	}
	return false
}

// Factory constructs the mode registered as id for the region env describes.
// It returns false for an unknown mode.
type Factory func(id ModeID, env Env) (ModeInstance, bool)
