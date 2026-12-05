package attractkit

import (
	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/surface/texteffect"
)

// Dwell bounds, in seconds: how long each run of a scene lasts.
const (
	MinDwell     = 6
	MaxDwell     = 120
	DefaultDwell = 20
)

// ClampDwell is d held within MinDwell..MaxDwell; zero or less is the default.
func ClampDwell(d int) int {
	if d <= 0 {
		return DefaultDwell
	}
	return min(max(d, MinDwell), MaxDwell)
}

// Frame is one resolved frame of a scene's show. The mode's animator fills in
// every animated value; a style only draws the scene and applies them.
//
// The zero values of the effect fields are "no effect".
type Frame struct {
	// Cycle counts the runs of the scene so far; it changes exactly when a new
	// run starts.
	Cycle int
	// Seed varies the scene's random choices from one run to the next.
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

// Effects switches each visual effect off. It stores opt-outs, so its zero
// value is every effect on and a policy literal that never mentions effects
// gets the full look. A slow panel draws none of the animated effects, and a
// 1-bit panel none of the tinted ones (glow, chroma, scanlines), regardless.
type Effects struct {
	NoGlitch    bool
	NoChroma    bool
	NoGlow      bool
	NoScanlines bool
	NoCRT       bool
}

// Glitch: the scene can tear in and out, and signal glitches burst while it plays.
func (e Effects) Glitch() bool { return !e.NoGlitch }

// Chroma: colour fringes either side of lit shapes, flaring with each glitch.
func (e Effects) Chroma() bool { return !e.NoChroma }

// Glow: a halo around everything lit.
func (e Effects) Glow() bool { return !e.NoGlow }

// Scanlines: CRT scanlines with a slow rolling band over the whole panel.
func (e Effects) Scanlines() bool { return !e.NoScanlines }

// CRT: the scene can arrive with a tube warming up and leave with it switching off.
func (e Effects) CRT() bool { return !e.NoCRT }

// EffectKey is one effect's policy key: its catalog option (a literal
// OptionDefinition in the mode's own source package, which clients read and
// buildtools/doccheck matches against the documentation) and the opt-out flag
// behind it.
type EffectKey struct {
	Option catalog.OptionDefinition
	// Off returns the opt-out flag this key controls.
	Off func(*Effects) *bool
}

// Key is the effect's policy key, e.g. "glitch".
func (k EffectKey) Key() string { return k.Option.Key }

// Get reports whether this effect is on in e.
func (k EffectKey) Get(e Effects) bool { return !*k.Off(&e) }

// Set turns this effect on or off in e.
func (k EffectKey) Set(e *Effects, on bool) { *k.Off(e) = !on }

// LookupEffect returns the effect switch named key from keys.
func LookupEffect(keys []EffectKey, key string) (EffectKey, bool) {
	for _, k := range keys {
		if k.Key() == key {
			return k, true
		}
	}
	return EffectKey{}, false
}
