// Package pager implements the "pager" display mode for the cyberHUD
// framework, tailing a configured data source (file, named pipe, or Unix
// domain socket) and rendering its text content on a display surface.
//
// The mode adapts its presentation strategy to the display hardware:
//
//   - Fast displays (OLED, TFT): the resolved style's sub-style picks the
//     animation. Plain styles (<capability>-<W>x<H>) scroll pixel by pixel at
//     approximately 30 fps, with velocity adaptation when buffered lines exceed
//     visible capacity. The -typer sub-styles reveal text character by
//     character at type_speed. The -smooth sub-styles scroll with a sub-pixel
//     position and eased speed changes, fading text in and out at the top and
//     bottom edges.
//   - Slow displays (slow refresh): full-page transitions using fade-out/fade-in
//     animation timed to a reading cadence derived from visible row count and a
//     configurable per-line reading time.
//
// Architecture:
//
//   - Catalog registration: the mode is registered via init() with ID "pager",
//     title and summary, and a "pager" command verb for runtime policy queries
//     and mutations.
//   - Policy and command handling: policykit holds the Policy (Source,
//     ScrollSpeed, TypeSpeed, MaxLines, Scan, Substyle, FadeOut, FadeIn,
//     LineTime and MaxWait) behind a lock, with per-key validation, atomic
//     mutation and formatted query/mutation responses.
//   - Data ingestion: a tailReader goroutine tails the configured data source,
//     splitting on newlines into a thread-safe line buffer.
//   - Rendering strategies: smooth scrolling for fast displays and page
//     transitions for slow displays, selected by the panel's capability.
package pager
