package attractkit

import (
	"time"

	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/catalog/policykit"
	"github.com/databeast/cyberhud/display/frameclock"
	"github.com/databeast/cyberhud/display/modeapi"
	displaymodes "github.com/databeast/cyberhud/display/modes"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// RegistryOf is the style registry of a single-scene attract mode whose own
// knobs are X.
type RegistryOf[X any] = style.Registry[ViewOf[X]]

// Registry is RegistryOf for a mode with no knobs of its own.
type Registry = RegistryOf[None]

// SpecOf declares a single-scene attract mode: what it is called, the scene it
// plays, the per-panel styles that place it, and the mode's own knobs.
type SpecOf[X any] struct {
	// ID is the mode's registry, catalog and command name.
	ID string
	// Title and Summary are the catalog's name and one-line description.
	Title, Summary string
	// Scene is what the mode plays. A mode with knobs binds them into the
	// scene's Draw in its styles (see Stage); the Mode reads only the
	// scene's Poster.
	Scene Scene
	// Registry holds the mode's styles, in registration order (the default
	// first, plain styles before their variants).
	Registry *RegistryOf[X]

	// Knobs are the mode's own console keys, listed before the kit's.
	Knobs []policykit.Key[X]
	// Default returns the knobs' defaults; nil is X's zero value.
	Default func() X
	// Normalize, when set, applies the knobs' rules that span keys.
	Normalize func(X) X
	// OnChange, when set, is called after every policy change with the
	// knobs before and after.
	OnChange func(prev, next X)
	// Speed, when set, is the region clock's speed for the knobs on the
	// panel in hints. The clock rebases on a change, so the scene's T is
	// speed-integrated and a new speed never jumps the picture.
	Speed func(x X, hints textlayout.TextHints) frameclock.Speed

	// Continuous plays the scene as one endless run instead of runs of
	// dwell seconds: no dwell key, no exits, T counts from the first frame.
	Continuous bool
	// Still is a continuous mode's slow-panel still: the T it shows, in
	// seconds.
	Still float64
	// Effects is the default effect switches; the zero value is every
	// effect on.
	Effects Effects
}

// Spec is SpecOf for a mode with no knobs of its own.
type Spec = SpecOf[None]

// ModeOf is a registered single-scene attract mode. It owns the mode's policy,
// its command verb and its catalog entry; NewMode registers them all.
type ModeOf[X any] struct {
	spec   SpecOf[X]
	policy *policykit.State[PolicyOf[X]]
}

// Mode is ModeOf for a mode with no knobs of its own.
type Mode = ModeOf[None]

// NewMode registers the mode with the catalog, the command table, the mode
// factory and the tick-rate table, and returns it. Style names are checked by
// the registry. Call it from a package-level variable initializer, so
// registration happens as the package is imported.
func NewMode[X any](spec SpecOf[X]) *ModeOf[X] {
	m := &ModeOf[X]{spec: spec}
	ps := policykit.Spec[PolicyOf[X]]{
		Verb: spec.ID,
		Default: func() PolicyOf[X] {
			p := PolicyOf[X]{Dwell: DefaultDwell, Effects: spec.Effects}
			if spec.Default != nil {
				p.Knobs = spec.Default()
			}
			return p
		},
		Keys: keysOf(spec.Knobs, !spec.Continuous, spec.Effects),
	}
	if spec.Normalize != nil {
		ps.Normalize = func(p PolicyOf[X]) PolicyOf[X] {
			p.Knobs = spec.Normalize(p.Knobs)
			return p
		}
	}
	if spec.OnChange != nil {
		ps.OnChange = func(prev, next PolicyOf[X]) { spec.OnChange(prev.Knobs, next.Knobs) }
	}
	m.policy = policykit.New(ps)

	displaymodes.RegisterFactory(spec.ID, func(env modeapi.Env) modeapi.ModeInstance {
		return &instance[X]{PanelHints: displaymodes.NewPanelHints(env), RegionClock: displaymodes.NewRegionClock(env), mode: m}
	})
	modeapi.RegisterTickRate(spec.ID, tickRate{})
	catalog.Register(catalog.Definition{
		ID:       spec.ID,
		Title:    spec.Title,
		Category: "Attract",
		Summary:  spec.Summary,
		Order:    200,
		// An attract mode has one look per panel, so there is no sub-style
		// to choose.
		Options: m.policy.Options(),
	})
	m.policy.Register("Query or set " + spec.Title + " display options.")
	return m
}

// ID is the mode's registry, catalog and command name.
func (m *ModeOf[X]) ID() string { return m.spec.ID }

// Registry is the mode's style registry.
func (m *ModeOf[X]) Registry() *RegistryOf[X] { return m.spec.Registry }

// GetPolicy returns the current policy.
func (m *ModeOf[X]) GetPolicy() PolicyOf[X] { return m.policy.Get() }

// SetPolicy replaces the policy, normalizing it first.
func (m *ModeOf[X]) SetPolicy(p PolicyOf[X]) { m.policy.Set(p) }

// Update edits the policy in place under its lock, then normalizes it, so a
// change to some fields cannot lose a concurrent change to others.
func (m *ModeOf[X]) Update(f func(*PolicyOf[X])) { m.policy.Update(f) }

// DefaultPolicy returns the mode's default policy.
func (m *ModeOf[X]) DefaultPolicy() PolicyOf[X] { return m.policy.Default() }

// Fingerprint encodes every key of p, for change detection.
func (m *ModeOf[X]) Fingerprint(p PolicyOf[X]) string { return m.policy.Fingerprint(p) }

// BuildView returns the view for the panel in hints at the frame instant now,
// advancing the animator a.
func (m *ModeOf[X]) BuildView(hints textlayout.TextHints, now time.Time, a *Animator) style.ViewData {
	v := m.view(hints, now, a, m.GetPolicy())
	res := style.ResolveStyle(m.spec.Registry, hints, modeapi.ModeID(m.spec.ID), "")
	return res.Finish(res.Style.Build(v, res.Context(hints).WithFrameTime(now)))
}

// view is the mode logic: the show's frame at now, with the policy's knobs
// and effect switches.
func (m *ModeOf[X]) view(hints textlayout.TextHints, now time.Time, a *Animator, p PolicyOf[X]) ViewOf[X] {
	return ViewOf[X]{
		Scene: m.spec.Scene,
		Frame: a.Frame(now, Opts{
			Animate:    style.IsFastPanel(hints),
			Dwell:      p.Dwell,
			Poster:     m.spec.Scene.Poster,
			Effects:    p.Effects,
			Continuous: m.spec.Continuous,
			Still:      m.spec.Still,
		}),
		Knobs:   p.Knobs,
		Effects: p.Effects,
	}
}

// instance implements modeapi.ModeInstance for a single-scene mode. It
// owns the region's hints and clock and the show's animator, so each region
// runs its own show.
type instance[X any] struct {
	displaymodes.PanelHints
	displaymodes.RegionClock
	mode *ModeOf[X]
	anim Animator
}

func (i *instance[X]) ID() string                     { return i.mode.spec.ID }
func (i *instance[X]) Activate()                      {} // frame-driven, no background work
func (i *instance[X]) Deactivate()                    {} // frame-driven, no background work
func (i *instance[X]) ActionHandler() modeapi.Handler { return nil }

// now is the frame instant on the region clock, at the knobs' speed.
func (i *instance[X]) now(hints textlayout.TextHints, p PolicyOf[X]) time.Time {
	if i.mode.spec.Speed != nil {
		i.ApplySpeed(i.mode.spec.Speed(p.Knobs, hints))
	}
	return i.Clock().Now()
}

func (i *instance[X]) BuildView() style.ViewData {
	if hints, ok := i.Hints(); ok {
		return i.mode.BuildView(hints, i.now(hints, i.mode.GetPolicy()), &i.anim)
	}
	return style.PlainText("error")
}

// tickRate is the modes' render cadence: they animate throughout, so they ask
// for the hardware's animation rate.
type tickRate struct{}

func (tickRate) PreferredTickInterval() time.Duration { return FrameTick }
