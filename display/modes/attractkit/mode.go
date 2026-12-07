package attractkit

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/catalog/cmdutil"
	displaymodes "github.com/databeast/cyberhud/display/modes"
	"github.com/databeast/cyberhud/display/region"
	"github.com/databeast/cyberhud/display/region/modehints"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/runtime/action"
)

// styleNamePattern is the regex every registered style name must match:
// <capability>-<WxH>. Style names are user-visible (policy values, panel
// aliases), so a typo is caught at startup rather than shipped.
var styleNamePattern = regexp.MustCompile(`^(mono-fast-|mono-slow-|grayscale-fast-|grayscale-slow-|color-fast-|color-slow-)\d+x\d+$`)

// Registry is the style registry of a single-scene attract mode.
type Registry = style.StyleRegistry[Snapshot, Policy]

// Spec declares a single-scene attract mode: what it is called, the scene it
// plays, and the per-panel styles that place it.
type Spec struct {
	// ID is the mode's registry, catalog and command name.
	ID string
	// Title and Summary are the catalog's name and one-line description.
	Title, Summary string
	// Scene is what the mode plays.
	Scene Scene
	// Registry holds the mode's styles, in registration order (the default
	// first, plain styles before their variants).
	Registry *Registry
}

// Mode is a registered single-scene attract mode. It owns the mode's policy,
// its command verb and its catalog entry; NewMode registers them all.
type Mode struct {
	spec Spec

	mu     sync.RWMutex
	policy Policy
}

// NewMode registers the mode with the catalog, the command table, the mode
// factory and the tick-rate table, and returns it. It panics on a style name
// that does not match <capability>-<WxH>. Call it from a package-level
// variable initializer, so registration happens as the package is imported.
func NewMode(spec Spec) *Mode {
	for _, s := range spec.Registry.Enumerate() {
		if !styleNamePattern.MatchString(s.Name()) {
			panic(fmt.Sprintf("%s: invalid style name %q does not match expected pattern %s", spec.ID, s.Name(), styleNamePattern.String()))
		}
	}
	m := &Mode{spec: spec, policy: DefaultPolicy()}

	displaymodes.RegisterFactory(spec.ID, func() displaymodes.ModeInstance { return &instance{mode: m} })
	region.RegisterTickRate(spec.ID, tickRate{})
	catalog.Register(catalog.Definition{
		ID:       spec.ID,
		Title:    spec.Title,
		Category: "Attract",
		Summary:  spec.Summary,
		Order:    200,
		Options:  m.catalogOptions(),
	})
	catalog.RegisterCommand(catalog.CommandDefinition{
		Verb:    spec.ID,
		Summary: "Query or set " + spec.Title + " display options.",
		Usage:   m.commandUsage(),
		Handle:  m.handler().Handle,
	})
	catalog.RegisterSnapshotter(spec.ID, snapshotter{m})
	return m
}

// ID is the mode's registry, catalog and command name.
func (m *Mode) ID() string { return m.spec.ID }

// Registry is the mode's style registry.
func (m *Mode) Registry() *Registry { return m.spec.Registry }

// GetPolicy returns the current policy.
func (m *Mode) GetPolicy() Policy {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.policy
}

// SetPolicy replaces the policy, normalizing it first.
func (m *Mode) SetPolicy(p Policy) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.policy = m.normalize(p)
}

// normalize drops a style the mode does not have and holds the dwell in range.
func (m *Mode) normalize(p Policy) Policy {
	p.Style = strings.ToLower(strings.TrimSpace(p.Style))
	if p.Style == AutoStyle || (p.Style != "" && m.spec.Registry.Lookup(p.Style) == nil) {
		p.Style = ""
	}
	p.Dwell = ClampDwell(p.Dwell)
	return p
}

// BuildView returns the view for the panel in hints at the frame instant now,
// advancing the animator a.
func (m *Mode) BuildView(hints textlayout.TextHints, now time.Time, a *Animator) style.ViewData {
	p := m.GetPolicy()
	snap := m.snapshot(hints, now, a, p)
	s, reason := style.ResolveStyle(m.spec.Registry, hints, m.spec.ID, p.Style)
	ctx := style.NewStyleContext(hints).WithFrameTime(now)
	vd := s.Build(snap, p, ctx)
	vd.StyleReport = style.ReportFor(s, reason, hints)
	return vd
}

// snapshot is the mode logic shared by BuildView and the cache key.
func (m *Mode) snapshot(hints textlayout.TextHints, now time.Time, a *Animator, p Policy) Snapshot {
	return Snapshot{Frame: a.Frame(now, Opts{
		Animate: style.IsFastPanel(hints),
		Dwell:   p.Dwell,
		Poster:  m.spec.Scene.Poster,
		Effects: p.Effects,
	})}
}

// instance implements displaymodes.ModeInstance for a single-scene mode. It
// owns the region clock and the show's animator, so each region runs its own
// show.
type instance struct {
	displaymodes.RegionClock
	mode *Mode
	anim Animator
}

func (i *instance) ID() string                    { return i.mode.spec.ID }
func (i *instance) Activate()                     {} // frame-driven, no background work
func (i *instance) Deactivate()                   {} // frame-driven, no background work
func (i *instance) ActionHandler() action.Handler { return nil }

func (i *instance) BuildView() style.ViewData {
	if hints, ok := modehints.Current(); ok {
		return i.mode.BuildView(hints, i.Clock().Now(), &i.anim)
	}
	return style.ViewData{Items: []string{"error"}}
}

func (i *instance) RenderCacheKey() uint32 {
	p := i.mode.GetPolicy()
	hints, ok := modehints.Current()
	if !ok {
		return region.CalcRegionCacheKey(p.Fingerprint())
	}
	now := i.Clock().Now()
	snap := i.mode.snapshot(hints, now, &i.anim, p)
	return CacheKey(snap.Frame, now, style.IsFastPanel(hints), p.Fingerprint())
}

// tickRate is the modes' render cadence: they animate throughout, so they ask
// for the hardware's animation rate.
type tickRate struct{}

func (tickRate) PreferredTickInterval() time.Duration { return FrameTick }

// catalogOptions is the policy's option list, with the style option's allowed
// values filled in from the registry.
func (m *Mode) catalogOptions() []catalog.OptionDefinition {
	opts := DefaultPolicy().Options()
	for i := range opts {
		if opts[i].Key == "style" {
			opts[i].Allowed = m.styleValues()
		}
	}
	return opts
}

// styleValues is every value the style key accepts: auto, then each
// registered style.
func (m *Mode) styleValues() []string {
	return append([]string{AutoStyle}, m.spec.Registry.RegisteredNames()...)
}

// snapshotter implements catalog.PolicySnapshotter for a mode.
type snapshotter struct{ m *Mode }

func (s snapshotter) SnapshotPolicy() map[string]interface{} { return s.m.GetPolicy().ToMap() }

func (s snapshotter) RestorePolicy(data map[string]interface{}) error {
	p := DefaultPolicy()
	if v, ok := data["style"].(string); ok {
		p.Style = v
	}
	if n, ok := cmdutil.ToInt(data["dwell"]); ok {
		p.Dwell = n
	}
	for _, k := range EffectKeys {
		if b, ok := data[k.Key()].(bool); ok {
			k.Set(&p.Effects, b)
		}
	}
	s.m.SetPolicy(p)
	return nil
}

// handler is the mode's command handler: style, dwell, and one bool per effect
// switch.
func (m *Mode) handler() *cmdutil.CmdHandler {
	keys := []cmdutil.KeyDef{
		{Name: "style", Validate: cmdutil.AllowedValidator(m.styleValues())},
		{Name: "dwell", Validate: dwellValidator},
	}
	for _, k := range EffectKeys {
		keys = append(keys, cmdutil.KeyDef{Name: k.Key(), Validate: cmdutil.BoolValidator()})
	}
	return &cmdutil.CmdHandler{
		Verb: m.spec.ID,
		Keys: keys,
		PostApply: m.spec.Registry.FitnessPostApply(modehints.Current, func() string {
			return m.GetPolicy().Style
		}),
		Get: func(key string) string {
			p := m.GetPolicy()
			switch key {
			case "style":
				if p.Style == "" {
					return AutoStyle
				}
				return p.Style
			case "dwell":
				return strconv.Itoa(p.Dwell)
			}
			if k, ok := LookupEffect(EffectKeys, key); ok {
				return strconv.FormatBool(k.Get(p.Effects))
			}
			return ""
		},
		Apply: func(key, value string) {
			m.mu.Lock()
			defer m.mu.Unlock()
			v := strings.ToLower(strings.TrimSpace(value))
			switch key {
			case "style":
				if v == AutoStyle {
					v = ""
				}
				m.policy.Style = v
				return
			case "dwell":
				if n, err := strconv.Atoi(v); err == nil {
					m.policy.Dwell = ClampDwell(n)
				}
				return
			}
			if k, ok := LookupEffect(EffectKeys, key); ok {
				if on, ok := cmdutil.ParseBool(v); ok {
					k.Set(&m.policy.Effects, on)
				}
			}
		},
	}
}

// dwellValidator accepts whole seconds from MinDwell to MaxDwell.
func dwellValidator(value string) string {
	if reason := cmdutil.IntValidator(MinDwell)(value); reason != "" {
		return reason
	}
	if n, _ := strconv.Atoi(strings.TrimSpace(value)); n > MaxDwell {
		return fmt.Sprintf("must be <= %d", MaxDwell)
	}
	return ""
}

// commandUsage is the usage line, generated from the same key set.
func (m *Mode) commandUsage() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s [style=<auto|name>] [dwell=<%d-%d>]", m.spec.ID, MinDwell, MaxDwell)
	for _, k := range EffectKeys {
		b.WriteString(" [" + k.Key() + "=<true|false>]")
	}
	return b.String()
}
