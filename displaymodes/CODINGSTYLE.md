# Coding Style for Display Modes

This file is the single source of truth for display-mode style conventions.

The canonical example of a display mode is **`displaymodes/systemd`**. When in
doubt, copy what it does. Its `doc.go` maps every part of the pattern to the
file that shows it.

## Core rule

Every supported panel gets its **own explicit style declaration and its own
build function**. That pair is the unit of change: editing one panel's look
touches that panel's declaration and function and nothing else.

A mode will usually also have a **shared engine**: one adaptive layout
function that every build function calls by default. The engine is a
convenience, never a requirement.

## Three ways to build a style

A style's build function can do any of these, and you choose per panel:

1. **Call the shared engine and return its view.** This is the default
   most panels use.
2. **Call the shared engine, then add your own calls.** Append sprites, adjust
   colors, or place extra elements on the view the engine built.
3. **Ignore the shared code completely and write your own from scratch.**
   Nothing obliges a style to call the engine. A panel that wants a different
   layout lays itself out by hand, with any widgets it likes.

On top of that, the engine can be tuned per panel through the declaration's
`Params` knobs, without writing any code.

## Idiomatic pattern

From `displaymodes/systemd/styles`:

```go
// core.go
type Params struct {
	// Knobs that tune the shared engine for one panel.
	Form     Form
	MaxTier  tiercatalog.Tier
	NoChrome bool

	// The style's own build function and entry point.
	BuildFn func(v source.View, ctx style.StyleContext, d def) style.ViewData
}

type def struct {
	id style.ID
	p  Params
}

// styles_240x240.go: one file per resolution, one declaration and one
// function per panel at that size. The name, color-fast-240x240, comes from
// the id.
var ColorFast240x240Style = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 240},
	p:  Params{BuildFn: buildColorFast240x240},
}

func buildColorFast240x240(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := ladderBuild(v, ctx, d.p) // 1. the shared engine
	// 2. per-style additions go here
	return vd
}
```

`source.View` is the mode's view model: what `BuildView` resolved from its
data and policy for this frame. A style never sees the raw policy.

Adding to the engine's view:

```go
func buildColorFast800x480(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := ladderBuild(v, ctx, d.p)
	band := image.Rect(0, 456, 800, 476)
	if s := stagePips(v.Frame, band, ladderDone, ladderDone, ladderFailed, 16); s != nil {
		vd.Sprites = append(vd.Sprites, *s)
	}
	return vd
}
```

Writing your own from scratch:

```go
func buildMonoFast128x32(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return myOwnStripLayout(v, ctx) // no shared code at all
}
```

Keep every declaration's `Params` block and build function even when they are
empty or only call the engine. They are the hook for changing that one panel
later; they are not dead code.

## Naming

- A style is named `<capability>-<W>x<H>`, e.g. `color-fast-240x240`,
  `mono-slow-250x122`.
- Its build function is the same name in camel case with a `build` prefix:
  `buildColorFast240x240`.
- Style names are user-visible (policy values, panel aliases). Never rename one.

## File layout

These rules are enforced by `buildtools/doccheck/mode_layout_test.go`.

- `styles/core.go`: `Params`, the `def` type, and its `style.Style` methods
- `styles/<engine>.go`: the shared engine (systemd: `ladder.go`), and any
  other shared style code (`pattern.go` for the pattern docs). Only
  per-resolution files are named `styles_*`.
- `styles/styles_<W>x<H>.go`: one file per resolution, holding every
  declaration and build function for that size, so a change to one panel
  touches one small file (e.g. `styles_240x240.go`)
- `registry.go` (mode package): `style.NewRegistry[...]` listing every def
  (a single-scene attract mode adds each def to its `styles.Set` instead, and
  registers `styles.Set.Ordered()`). The registry checks every name at
  startup, so a mode carries no name check of its own
- `cmd.go` (mode package): only for commands `policykit` cannot derive (for
  example qrcode's `add` and `remove`), or a catalog registration kept apart
  from the instance
- No style code under `tests/`: tests live beside the code or in `tests/`,
  styles only in `styles/`

## Who decides what

- **The mode** decides what to show and when: it samples data, owns animation
  timing, and resolves every animated value into the snapshot it hands the
  style (systemd: `animate.go` fills `Snapshot.Frame`).
- **A style** decides only where things go and how big they are. It never
  reads a clock and never interprets data.

## Building a layout

Follow the `style-layout` skill (`.kiro/skills/style-layout/SKILL.md`). In short:

```go
m := ctx.Metrics(tier) // measure with the font the row is drawn in
rows := []style.RowSpec{{Text: title, Font: m}, {Text: detail, Font: ctx.Metrics(tiercatalog.TierSmall)}}
return style.ViewData{Text: ctx.LayoutRows(paddingPct, rows)}
```

The `TextBlock` carries each row's font, offset and height and the block's
geometry; the renderer draws exactly that.

- Size text **down** until it fits (`ctx.FitTier`). Never truncate, never
  ellipsize: the bitmap fonts are ASCII-only and an ellipsis renders as a
  missing-glyph box.
- When nothing readable fits, show something meaningful without text
  (systemd falls back to stage pips) rather than clipped text.

## Registry rule

Register styles in capability order. The first entry is the default.

```go
var registry = style.NewRegistry[source.View](
	styles.MonoSlow104x212Style,
	styles.MonoSlow122x250Style,
	// ...
)
```

A single-scene attract mode's `kit.StyleSet` orders its styles itself: by
capability, then the `Default` style, then by panel area, a portrait panel
before its landscape twin.

## Hardware aliases

Register panel defaults in `hardware/panels/*/panel.go`:

```go
style.RegisterAliases("panel-name", map[string]string{
	"clock":   "color-fast-240x240",
	"systemd": "color-fast-240x240",
})
```

## Capability guidance

Decide behavior from the panel's capability (`ctx.Cap()`), not from the style
name:

- **Slow panels** (MonoSlow, GrayscaleSlow, ColorSlow): draw a
  settled frame. No animation, no ticking counters. Pass the zero time to
  time-driven widgets (`ctx.Cap().Fast()` is false).
- **1-bit panels** (MonoSlow, MonoFast): mid-gray vanishes and an accent color
  may fall either side of the on threshold. Draw in white, carry state with
  shapes and markers, and fade with the ordered-dither dissolve
  (`texteffect.FadeStyleFor(ctx.Cap())`).
- **Grayscale panels**: gray levels are available; use them for secondary
  text.
- **Color panels**: full color and decoration.

## Visual effects

Use the shared, stateless effects rather than writing your own:

- `display/surface/texteffect`: Decrypt, Typewriter, Fade (Dissolve/Blend),
  Progress
- `display/widgets/backdrop`: Grid, Shimmer
- `display/widgets/greeble`: Brackets, Pips
- `display/widgets/sweep`: Scanline
- `display/widgets/odometer`: rolling digit readouts
- `display/widgets/nixie`: glowing nixie tube digits and separators

Each is a pure function of its config and a frame time or progress. Make
every effect a policy switch, as systemd does with `source.EffectKeys`.

## Policy

Declare the policy once, with `display/catalog/policykit`, and let the kit
derive everything else: the command handler, the usage line, the catalog
options, the saved-policy map, its restore and the fingerprint. Do not write
a `cmd.go`, a snapshotter or `Options`/`ToMap`/`Fingerprint` methods by hand.

```go
// source/policy.go
var Accents = policykit.Enum(sharedcolor.StandardAccents...)

var Keys = []policykit.Key[Policy]{
	policykit.Field("color_accent", Accents, func(p *Policy) *sharedcolor.AccentName { return &p.ColorAccent }, "Boot progress accent color."),
	policykit.Switches(func(p *Policy) *Effects { return &p.Effects }, EffectKeys...),
}

// policy.go
var policy = policykit.New(policykit.Spec[source.Policy]{
	Verb: "systemd", Default: source.DefaultPolicy, Keys: source.Keys,
})

func init() { policy.Register("Query or set systemd display options.") }
```

- Accent settings use the shared `sharedcolor.AccentName`, with
  `StandardAccents` or the mode's own subset.
- Give other enumerated values their own type through `policykit.Enum`, and
  intervals `time.Duration` through `DurationMS`/`DurationS` (the key name and
  integer wire value stay the same).
- Register the catalog definition with `Options: policy.Options()`.
- Side effects of a change go in `Spec.OnChange`; read-modify-write goes
  through `State.Update`, never Get then Set.

## Exceptions

- **Attract modes** may use parameterized structs when one code path must cover
  many resolutions.
- Use a closure for registry construction only when the registry needs extra
  setup.

## Validation

- Build the package
- Run the mode tests
- Regenerate and verify snapshots (PNG for every style; GIFs for animated
  styles)
- Keep per-style names stable; aliases depend on them

## Rule of thumb

If you need a new display-mode style document, update this file instead.
