package displaymodes

import (
	"github.com/databeast/cyberhud/display/modeapi"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// PanelHints is embeddable per-instance storage for the hosting region's text
// hints, filled at construction from the mode's [modeapi.Env]:
//
//	type instance struct {
//	    displaymodes.PanelHints
//	}
//
//	func newInstance(env modeapi.Env) modeapi.ModeInstance {
//	    return &instance{PanelHints: displaymodes.NewPanelHints(env)}
//	}
//
//	func (i *instance) BuildView() style.ViewData {
//	    hints, ok := i.Hints()
//	    ...
//	}
//
// Hints are per-region data, so they are per-instance state: two regions
// running the same mode each hold their own (Req 8). There is no process-wide
// fallback.
type PanelHints struct {
	hints textlayout.TextHints
	set   bool
}

// NewPanelHints holds env's hints. A zero-sized region holds none.
func NewPanelHints(env modeapi.Env) PanelHints {
	return PanelHints{hints: env.Hints, set: env.Hints.PixelWidth > 0 && env.Hints.PixelHeight > 0}
}

// SetPanelHints replaces the held hints. Only for tests that build an
// instance outside a region; a region passes its hints at construction.
func (p *PanelHints) SetPanelHints(hints textlayout.TextHints) {
	p.hints, p.set = hints, true
}

// Hints returns the hosting region's hints, and whether there are any.
func (p *PanelHints) Hints() (textlayout.TextHints, bool) {
	return p.hints, p.set
}
