package displaymodes

import "github.com/databeast/cyberhud/display/modeapi"

// ModeFactory constructs a modeapi.ModeInstance for the region env describes.
//
// The region's hints and clock arrive here, at construction (Req 8.1). Embed
// [PanelHints] and [RegionClock] and fill them from env to keep them:
//
//	func newInstance(env modeapi.Env) modeapi.ModeInstance {
//	    return &instance{PanelHints: displaymodes.NewPanelHints(env), RegionClock: displaymodes.NewRegionClock(env)}
//	}
//
// Modes that need hardware access (scanner, GPIO manager) import those
// singletons directly.
type ModeFactory func(env modeapi.Env) modeapi.ModeInstance
