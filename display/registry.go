package display

import (
	"strings"
	"sync"

	"github.com/databeast/cyberhud/display/modeapi"
)

// ModeFactory constructs a modeapi.ModeInstance for the region env describes.
//
// The region's hints and clock arrive here, at construction. Embed
// [modeapi.PanelHints] and [modeapi.RegionClock] and fill them from env to keep
// them:
//
//	func newInstance(env modeapi.Env) modeapi.ModeInstance {
//	    return &instance{PanelHints: modeapi.NewPanelHints(env), RegionClock: modeapi.NewRegionClock(env)}
//	}
//
// Modes that need hardware access (scanner, GPIO manager) import those
// singletons directly.
type ModeFactory func(env modeapi.Env) modeapi.ModeInstance

// registryMu protects concurrent access to the factories map.
var registryMu sync.RWMutex

// factories holds instance-based mode registrations keyed by normalized mode ID.
var factories = map[string]ModeFactory{}

// RegisterFactory is called by mode packages in their init() to self-register
// a factory for the given mode ID. The ID is normalized (lowercased, trimmed).
//
// Panics if id is empty/whitespace-only after normalization or if factory is nil.
// If a factory already exists for the normalized ID it is silently overwritten.
func RegisterFactory(id string, factory ModeFactory) {
	id = strings.ToLower(strings.TrimSpace(id))
	if id == "" {
		panic("display.RegisterFactory: id must not be empty or whitespace-only")
	}
	if factory == nil {
		panic("display.RegisterFactory: factory must not be nil")
	}

	registryMu.Lock()
	defer registryMu.Unlock()
	factories[id] = factory
}

// GetInstance returns a freshly constructed modeapi.ModeInstance for the given
// mode ID, for the region env describes. The ID is normalized before lookup.
// Returns (nil, false) if the mode is unknown.
//
// Each call constructs a new instance — no caching is performed.
func GetInstance(id string, env modeapi.Env) (modeapi.ModeInstance, bool) {
	id = strings.ToLower(strings.TrimSpace(id))

	registryMu.RLock()
	factory, ok := factories[id]
	registryMu.RUnlock()
	if !ok {
		return nil, false
	}
	return factory(env), true
}

// FactoryWithWarnings is the registry as a modeapi.Factory, with warnings in
// every instance's Env, for the daemon and the snapshot harness to give their
// regions.
func FactoryWithWarnings(warnings []string) modeapi.Factory {
	return func(id modeapi.ModeID, env modeapi.Env) (modeapi.ModeInstance, bool) {
		env.Warnings = warnings
		return GetInstance(string(id), env)
	}
}

// IsKnownInstance reports whether a mode ID has a factory in the registry.
func IsKnownInstance(id string) bool {
	id = strings.ToLower(strings.TrimSpace(id))

	registryMu.RLock()
	defer registryMu.RUnlock()

	_, ok := factories[id]
	return ok
}
