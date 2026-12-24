// Package gpio implements the GPIO pin monitoring display mode for cyberHUD.
// It renders real-time GPIO pin states as one live-functions view (a board map
// on roomy panels, a paged list elsewhere) through per-resolution styles for
// every capability class. The "map" sub-style draws the board map on any
// panel, however small; the "buses" sub-style lists each bus in detail (its
// pins by role, how busy it is from the sampler's share of samples away from
// idle, and what the kernel and the STEMMA scanner say is on it); the
// "panel" sub-style lists the pins the display panel itself uses, which every
// other view leaves out, each with what it is doing (the manager watches them
// read-only: PanelSnapshot).
//
// Architecture:
//
//  1. Registry-based dispatch: a style.NewRegistry[GpioSnapshot] holding the
//     resolution-specific styles; style.ResolveStyle picks the one that fits
//     each region. The snapshot carries the colors the policy resolves to, so
//     styles never read the policy.
//  2. Layout: each style takes its layout calculator from ctx.Layout to get the
//     content area and available pixel dimensions for consistent sprite
//     placement across all panel geometries.
//  3. Compositor: widgets.NewCompositor assembles the LED indicator and text
//     label sprites into one sprite list, applying per-widget suppression
//     rules based on panel capabilities.
//  4. SuppressOnSlow: on slow panels the compositor is configured with
//     widgets.SuppressOnSlow, which drops the LED dots. The text label on each
//     row already carries the full identity and state.
//  5. Paging: a list style reports how many rows a page holds (PageRows); the
//     mode's source.Pager picks the page shown from the region clock, turning
//     every dwell and jumping to a page whose function changed off screen, and
//     the snapshot carries only that page's rows. The style places them and a
//     page marker.
//  6. Metrics: the label face's own metrics (face.Metrics()) are used to clip
//     and place each row, so layout and drawing agree on one font.
//  7. Colors: the policy's fgcolor accent and its dimmed form (sharedcolor.Dim)
//     arrive in the snapshot and color the lit and unlit rows.
//
// For the structure a new display mode should follow, see displaymodes/systemd,
// the canonical example.
//
// # User Experience
//
// Promise (verbatim from the catalog registration in cmd.go):
//
//	Title:   "GPIO"
//	Summary: "What the GPIO header is doing: driven and read pins with their
//	          levels, and which buses are up."
//
// Class: informational
//
// Context — why this mode exists: the deployment target is a HEADLESS machine
// whose only video feedback is this small panel. Nobody is SSH'd in; the screen
// is the single window into what the GPIO header is actually doing. So the mode
// answers one question at arm's length: "is the hardware doing what I deployed
// it to do?" Steadiness reads as "fine"; a change you notice is the event that
// makes you walk over.
//
// Where the truth comes from: hardware/gpio's sampler reads every tracked
// pin's function and level from the SoC 50 times a second, whoever configured
// the pin, and tells a cycling pin from a steady one by its level changes over
// a 2 s window.
//
// What it shows — the LIVE FUNCTIONS of the header, one row each:
//   - A STANDALONE digital pin (output or input) appears individually: its
//     identity (number) + mode (OUT/IN) + level (HI/LO). For these lone lines
//     the level is the whole point. A CYCLING pin (a blinking LED) shows its
//     rate ("~1Hz") instead, with a rounded-square mark, never the level a
//     frame happened to catch.
//   - A BUS / peripheral (SPI0, I2C1, UART0, PWM0, …) spanning several pins
//     COLLAPSES to a single row showing the bus name + "up". Its member pins'
//     individual levels are noise; its presence is the signal. The grouping is
//     derived live from the driver's reported pin function (periph Func()), not
//     a hardcoded table.
//   - UNCONFIGURED/dead pins produce NO row. "Nothing" is not worth screen space
//     on a headless box's only display.
//
// Row order (most actionable first): standalone outputs, then standalone inputs,
// then buses.
//
// Invariants (must hold — a usability defect if violated):
//   - Each row is legible: identity and state both readable, text not clipped at
//     edges, rows not overlapping or desynced from their indicator dot.
//   - A bus appears exactly once (collapsed), never as its individual member
//     pins. A standalone pin appears individually, never merged.
//   - Dead pins are absent. A screen full of idle/unconfigured rows is a defect.
//   - Rows fill the available height rather than clumping at the top.
//   - Indicator dots render as solid marks, not tofu.
//   - Every live function is reachable: a list too long for the panel pages,
//     with a page marker, rather than dropping rows. A function that changes on
//     a page not showing brings its page up at once.
//
// Intentional (do NOT report as defects):
//   - A calm, steady screen is the desired resting state — "everything's fine".
//     There is deliberately no animation or flash; the screen simply reflects
//     current truth every refresh and the viewer's memory supplies the delta.
//     The one motion is a long list turning its pages every dwell (2 s by
//     default); a list that fits never moves.
//   - On slow panels the indicator dots are dropped; the text row
//     carries the full identity+state, so this loses nothing.
//   - Color-coding (accent for live/HIGH, dimmed for LOW) is policy- and
//     capability-driven; a mono panel showing no color is expected.
//   - On a tiny strip the rows get fewer and tighter per page, but stay
//     per-function — never collapsed into an aggregate count.
//   - The "map" sub-style has no text at all: on a small panel its pads are a
//     few pixels, and position is the only identity.
//
// Not verifiable from a single still frame:
//   - "Change as signal" is inherently cross-frame: a still cannot show that a
//     row looks different than it did a moment ago.
//
// Per-resolution notes:
//   - Roomy panels: full rows (dot + "17 OUT HI" / "SPI0 up"), distributed down
//     the panel.
//   - Narrow/portrait and tiny panels: same per-function rows, clipped text
//     and fewer rows a page; identity is preserved, never replaced by a tally.
package gpio
