package styles

// Core layout dispatch for WiFi styles.
//
// Every per-resolution style in this package is declared as a `def` value in
// its styles_WxH.go file: a name, the surface requirements it targets, and a
// Params block of hand-tweakable knobs. The def's Build method dispatches to
// the shared WiFi layouts, adjusted by those Params.
//
// To hand-tweak WiFi for a specific display, edit that resolution's Params -
// or set Params.BuildFn for a fully bespoke layout.

import (
	"github.com/databeast/cyberhud/display/border"
	"github.com/databeast/cyberhud/display/decorations"
	"github.com/databeast/cyberhud/display/modes/wifi/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// Params holds the hand-tweakable knobs for a single per-resolution WiFi style.
// The zero value produces the shared placeholder layout used by unimplemented
// legacy skeleton styles.
type Params struct {
	// MonoSlow selects the shared polished mono slow-refresh WiFi layout.
	// Retained for backward compatibility with existing styles that set it.
	MonoSlow bool

	// Fast selects the shared fast-refresh layout engine (icons, bars, progress).
	Fast bool

	// Color enables accent color rendering in the Fast layout engine.
	Color bool

	// BuildFn, when set, replaces the core layout entirely for this style.
	BuildFn func(data source.WifiData, opt source.Settings, ctx style.StyleContext, d def) style.ViewData

	// Decor is this style's decoration defaults (border frame, wallpaper).
	// Nil means the layout engine's: the slow e-paper engine is framed, the
	// fast one is not.
	Decor decorations.Defaults
}

// slowEngineDecor is the frame the slow e-paper engine's design includes.
var slowEngineDecor = border.On("sharp")

// DecorationDefaults implements style.DecorationDefaulter.
func (d def) DecorationDefaults() decorations.Defaults {
	if d.p.Decor != nil {
		return d.p.Decor
	}
	if d.p.BuildFn == nil && !d.p.Fast {
		return slowEngineDecor
	}
	return nil
}

// def is the declaration form of a WiFi style: its identity, the text it
// needs the panel to hold, and its layout tweaks. It implements
// style.Style[source.View].
type def struct {
	id   style.ID
	need style.TextNeed
	p    Params
}

var _ style.Style[source.View] = def{}

func (d def) ID() style.ID { return d.id }

func (d def) Requirements() style.SurfaceRequirements { return d.id.RequirementsWith(d.need) }

func (d def) Supports(hints textlayout.TextHints) style.Fitness {
	return style.EvaluateFitness(d.Requirements(), hints)
}

func (d def) Build(v source.View, ctx style.StyleContext) style.ViewData {
	data, opt := v.Data, v.Settings
	if d.p.BuildFn != nil {
		return d.p.BuildFn(data, opt, ctx, d)
	}
	if d.p.Fast {
		// Fast-refresh panels (color/grayscale/mono OLED, TFT) get the
		// signal-forward layout: an arc gauge hero, SSID, IP footer, trivia
		// off by default. The engine degrades internally on panels too small
		// for the gauge.
		return buildSignalForwardWifi(data, opt, ctx, d)
	}
	// MonoSlow flag or zero-value Params both dispatch to the static e-paper
	// engine. An anti-aliased arc gauge is wrong for 1-bit no-refresh displays,
	// so these keep a static, signal-first layout rendered with e-paper-safe
	// widgets (segmented bar instead of the arc) rather than the gauge.
	return buildSlowWifi(data, opt, ctx, d)
}
