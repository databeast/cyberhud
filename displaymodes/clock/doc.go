// Package clock implements the "clock" display mode: the time of day, with
// optional date, weekday, LED seconds indicator, seconds bar and day-progress
// sparkline, on every supported hardware panel.
//
// # Architecture: Policy Resolved Once / Delegated Layout
//
// The clock mode splits its work across two layers so that resolution-specific
// styles share almost all of their code:
//
//   - Policy resolution (what/when): BuildView turns the live Policy into a
//     source.View with source.ViewOf. The View carries the policy already
//     resolved into switches (ShowDate, ShowLED, SecondsBar, ...) and the
//     accent color. Styles never see the Policy itself.
//
//   - Layout logic (where/how big): each style's Build method places the rows
//     and widgets for its target panel from the View. The shared core layouts
//     (adaptiveBuild and fastBuild in styles/core.go) hold the row logic, and
//     appendClockWidgets (styles/widgets.go) holds the widget-inclusion and
//     suppression rules, so every style that calls it inherits them.
//
// A style is declared as a styleDef: its identity plus a Params block of
// knobs. A new style only needs to provide layout numbers for its target
// dimensions.
//
// # Concrete Example: Border Frame
//
// The border frame is the framework's, configured by the border_* keys every
// mode shares (package display/border). The clock contributes only defaults:
//
//  1. Its mode default (borderDefault in policy.go) asks for the rounded theme
//     in the accent color, and turns the frame on for mono panels.
//  2. Its styles report the clock's foreground color as ViewData.Accent,
//     which border_color=accent draws in.
//  3. The mono-slow poster style declares a style default in its Params.Decor:
//     a sharp frame, on.
//
// A new 480×800 style added tomorrow inherits all of it with no code. A style
// that wants its content clear of the frame insets by ctx.Border().Inset().
//
// # Sub-style: odometer
//
// Fast panels from 240 px wide (and mono-fast-128x64) also register an
// "-odometer" variant of their style, for example "color-fast-320x240-odometer".
// It draws the time on rolling digit wheels (display/widgets/odometer): seconds
// turn in the last quarter of each second, and minutes and hours roll when they
// carry. It is selected only by naming it in the substyle option, never by panel
// fitness.
//
// The variant declares Params.Cadence, and the mode's tick provider
// (cadence.go) speeds the region up to that interval.
//
// # Sub-style: nixie
//
// Every panel size and capability registers a "-nixie" variant (nixie_variants.go),
// for example "color-fast-320x240-nixie". It draws the time in nixie tubes
// (display/widgets/nixie), one glass tube per digit, with the date, weekday and
// AM/PM as text below. nixieBuild (styles/nixie.go) is the one engine behind all
// of them:
//
//   - Color and grayscale fast panels get glowing tubes: the ten cathodes show
//     faintly and the current figure glows, orange on color and white on
//     grayscale (the fgcolor option does not recolor it). A cathode hands over
//     to the next in the last fifth of each second, so these styles declare a
//     Params.Cadence.
//   - Mono panels and every slow panel get flat tubes: an outline and a solid
//     figure that hold still, because shading dithers into noise there.
//   - The tubes sit in one row; where that would make them small, the seconds
//     are dropped or hours, minutes and seconds stack. Date, weekday and AM/PM
//     rows are dropped from the end when they would shrink the tubes, and a
//     panel too small for tubes shows the plain clock.
//
// Like the odometer it is selected only by naming it in the substyle option.
//
// # Guidance for Adding Styles
//
//  1. Keep widget-inclusion decisions out of style Build functions. They live
//     in appendClockWidgets, which uses Compositor.AddIf, so the rules stay
//     centralized and testable in one place.
//  2. Keep style Build functions mechanical: compute text positions, vertical
//     centering and content bounds for the target resolution.
//  3. Declare the style in its styles_WxH.go file as a styleDef and register it
//     in styles.go.
//
// # Framework Integration Points
//
//   - Catalog registration: the mode and its options are registered via init()
//     with typed option metadata, summaries, defaults, and allowed-value lists.
//   - Policy and command handling: policykit builds the "clock" command handler,
//     per-key validation and normalization from the keys in policy.go and
//     source/policy.go, so the mode never enters an undefined state.
//   - Style dispatch: a style.NewRegistry[source.View] holds the
//     resolution-specific styles. BuildView resolves one by sub-style, alias or
//     fitness with style.ResolveStyle.
//   - Panel hints: the instance embeds PanelHints, filled from the region's Env
//     at construction.
//   - Actions: the instance advertises policykit.NextStyle and handles it in
//     Invoke, which cycles the sub-style.
//   - Empty-view guard: modekit.GuardEmptyItems keeps a view with no text
//     rows from rendering blank.
//   - Widget sprite compositing: LED seconds indicator, progress bar
//     (horizontal and pie) and sparkline daybar sprites, conditionally
//     appended to the ViewData by appendClockWidgets based on policy switches
//     and panel dimension thresholds. The border frame is the framework's.
package clock
