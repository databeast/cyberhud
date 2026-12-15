// Package displaymode is the minimal, compilable skeleton for a new cyberHUD
// display mode. Copy it to start a mode, then grow it toward the canonical
// complete example, display/modes/systemd, whose doc.go maps every part of the
// pattern (data, animation, styles, policy, tests) to the file that shows it.
//
// This skeleton demonstrates every required integration point without any
// real data:
//
//   - Catalog registration: mode and command definitions registered via init()
//     with typed option metadata, summaries, defaults, and allowed-value lists
//     (displaymode.go).
//   - Command handling: CLI verb processing with per-key validation, atomic
//     policy mutation, and formatted query responses via cmdutil.CmdHandler.
//   - Policy definition and normalization: a thread-safe Policy struct with
//     field-level normalization and fallback to safe defaults.
//   - Change detection: RenderCacheKey() returns a deterministic fingerprint so
//     the display runtime can skip re-renders when nothing changed.
//   - Sub-styles: the substyle key picks a presentation variant (the suffix
//     after <capability>-<WxH>, such as "graphics"); each region then draws
//     the best-fitting style of that variant, or the best-fitting style of
//     all when the key is empty.
//   - Action handler: a Handler implementing action.Handler for logical UI
//     input (directional navigation and primary/secondary actions).
//
// # Styles: one def and one build function per panel
//
// Every supported panel is declared in its resolution's file,
// styles_<W>x<H>.go, as its own def (a name, its surface requirements, and
// Params) with its own build function. That
// pair is the unit of change: editing one panel touches its def and function
// and nothing else. A build function can do any of three things:
//
//  1. Call the shared engine, templateBuild (styles_core.go), and return its
//     view. Most panels here do this.
//  2. Call the engine, then add its own calls. buildColorFast800x480 adds
//     corner brackets on top of the engine's view.
//  3. Ignore the shared code completely and write its own layout from
//     scratch. buildColorFast240x240Graphics (styles_240x240.go) calls
//     loadWallBuild (style_graphics_example.go) and never touches the engine.
//
// The engine can also be tuned per panel through Params without writing any
// code: the mono-fast-128x32 def caps its font size with MaxTier.
//
// Keep every def's Params and build function even when they only call the
// engine. They are the hook for changing that one panel later, not dead code.
//
// # Rules every style follows
//
//   - A style decides only where things go and how big they are. The mode
//     resolves data (and, for an animated mode, every animated value) into
//     the Snapshot first; a style never reads a clock and never interprets
//     data.
//   - Text is sized DOWN until it fits, never truncated or ellipsized. The
//     bitmap fonts are ASCII-only, so an ellipsis renders as a missing-glyph
//     box.
//   - Layout follows the style-layout recipe (.kiro/skills/style-layout):
//     ctx.Layout, ctx.Metrics for the tier you emit, LayoutRows once, and the
//     whole solution returned in ViewData. templateBuild is a short example.
//   - Behavior follows the panel's capability (ctx.Cap()): slow panels get a
//     settled frame, 1-bit panels draw in white and carry state with shapes.
//
// Conventions in full: display/modes/CODINGSTYLE.md.
//
// # Text and graphics together
//
// A ViewData is drawn through two planes: the row text plane (Items, laid out
// by the row solution the style returns) and the pixel sprite plane (Sprites,
// at absolute coordinates). To put graphics beside text, either place sprites
// in the exact bands the row solution defines (systemd's rowBands), or commit
// the whole view to the sprite plane and leave Items empty. The graphics
// example shows the second; see its file comment for why naive mixing drifts.
//
// # Visual effects
//
// Shared, stateless effects any mode can use: display/surface/texteffect
// (decrypt, typewriter, fade with a dither dissolve for 1-bit panels),
// display/widgets/backdrop (grid, shimmer), display/widgets/greeble
// (brackets, pips), display/widgets/sweep (scanline) and
// display/widgets/odometer (rolling digits). systemd shows all of them in use,
// each behind a policy switch.
package displaymode
