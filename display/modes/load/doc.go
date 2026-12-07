// Package load implements the "load" display mode: the processes straining
// the host right now, and why, for a semi-headless box whose only screen is
// the cyberHUD panel.
//
// Per-process CPU comes from runtime/host (ProcessLoad over /proc via
// procfs), measured in cores (1.0 = one core fully busy). source/ owns the
// sampling lifecycle: Activate starts a background loop that reads the
// process table every source.SampleInterval (1s) and Deactivate stops it.
// source/strain.go turns each reading into the strain list: grouping by
// command name, smoothing (FastTau for shown values, SlowTau for severity),
// entry and exit thresholds (EnterAt, ExitBelow), lingering (LingerFor), and
// severity order with hysteresis (OvertakeMargin). Rendering only reads the
// latest snapshot.
//
// Styles are registered per panel in loadRegistry (registry.go) and dispatched
// by fitness; each style's BuildFn calls the shared strainListBuild engine in
// styles/strain_list.go, which composes outward from the panel centre.
//
// # User Experience
//
// Promise (verbatim from the catalog registration in instance.go):
//
//	Title:   "Load"
//	Summary: "Processes straining the system right now, and why."
//
// Class: informational. The host is semi-headless and this panel is its head:
// the mode exists to make a misbehaving process obvious at a glance, and to
// keep a healthy box calm. It is a list of things straining the system, not a
// leaderboard of everything running.
//
// At its best: the eye lands at the centre of the panel, so the centre holds
// what matters most. Under strain, the most severe item is the hero, dead
// centre and large: WHAT (command name, "xN" when several processes share
// it) over WHY (e.g. "CPU 180%"). The other items surround it, alternating
// below and above by severity, each ring out one font tier smaller, so
// prominence falls off with distance from the centre. A healthy box shows the
// machine load in the centre, large and calm. A thick band along the top edge
// is peripheral context: the last minute of whole-machine load as a filled
// sparkline, newest at the right, colored by sustained load, pulsing slowly
// while the machine is in alarm (source.AlarmAt) so a struggling box draws
// the eye and a calm one stays still. A runaway process turns red and
// takes the centre; a brief burst shows its number but stays calm in color.
//
// Invariants (must hold — a usability defect if violated):
//   - Text is legible with correct glyphs; no tofu or overlap.
//   - The most severe item is centred on the panel; severity falls off with
//     distance from the centre; severity color tracks sustained load.
//   - Nothing touches the panel edges (content padding).
//   - Nothing below the strain threshold is listed; a healthy box shows the
//     machine load in the centre, not rows of near-zero values.
//   - Text is never ellipsized; a row that does not fit steps down a size.
//
// Intentional (do NOT report as defects):
//   - Rows of different sizes: size encodes distance from the hero.
//   - Rows alternating below and above the hero: that is severity order.
//   - A dimmed entry: it has stopped straining and is about to leave.
//   - A ring row showing only a name at the smallest size: what before why.
//   - Unrelated programs sharing a command name are merged into one entry.
//
// Not verifiable from a single still frame:
//   - Entries joining, lingering and leaving; severity rising over time.
//   - The alarm pulse (fast panels only; slow panels render it still).
//
// Per-panel notes:
//   - On color panels severity is encoded green→amber→red; on mono/grayscale
//     panels the order and the "why" text carry it.
//   - Panels too small for text (the smallest font cannot fit "CPU 100%":
//     32x128 strips, LED matrices) show only the machine load bar, filling
//     the panel, bottom-to-top when taller than wide. That is intentional,
//     not a defect.
package load
