// Package cpu implements the "cpu" display mode: a live wall of per-core CPU
// load bars for the host the cyberHUD is attached to.
//
// Utilization comes from runtime/host (CPUUtilization over /proc/stat via
// procfs). It is a delta between two counter readings, so source/ owns the
// sampling lifecycle: Activate starts a background loop that takes a reading
// every source.SampleInterval (1s) and Deactivate stops it. Rendering only
// reads the latest result, so the frame rate (and any animation) never
// changes the sampling window.
//
// Styles are registered per panel in cpuRegistry (registry.go) and dispatched
// by fitness. Each panel has a plain style (e.g. "color-fast-240x240") that
// fitness selects by default and builds through defaultBuild in
// styles/core.go, plus one explicit style per sub-style
// ("color-fast-240x240-cores-bars"). Sub-styles:
//   - cores-bars (the default): one horizontal bar per core, engine
//     coresBarsBuild in styles/cores_bars.go.
//   - combined-gauge: one 270° arc gauge for overall load (the mean across
//     cores) with "CPU" in its hub, engine combinedGaugeBuild in
//     styles/combined_gauge.go.
//
// # User Experience
//
// Promise (verbatim from the catalog registration in instance.go):
//
//	Title:   "CPU"
//	Summary: "Live per-core CPU load as a wall of bars."
//
// Class: informational. Function first: a user picks this to answer "how hard
// is every core working, right now?"
//
// At its best: one bar PER CORE, filling the panel as a tidy stack, every core
// always shown (idle cores draw an empty track, never vanish), each bar's FILL
// and COLOR carrying the load (cool green at idle climbing through amber to an
// urgent red near saturation) so a glance across the wall reads the machine's
// effort instantly, like a mixing desk's meters. The percentage is the
// caption; the color is the headline. A flat monochrome bar that ignores load,
// or a panel showing only the first few cores, squanders the point of the mode.
//
// Invariants (must hold — a usability defect if violated):
//   - Text is legible with correct glyphs; no tofu, overlap, or clipping of the
//     percentages.
//   - Every core the sampler reports is shown with a visible bar or empty track.
//     Labels give way first: when "N:pct%" labels would not fit beside the
//     bars, or would not leave room for every core, cores-bars drops them and
//     draws bars only. Only when even bar-only rows cannot fit does the wall
//     cap at the rows that fit.
//   - Text never clips: a label or caption that does not fit is omitted.
//   - The wall fills its panel; large dead space reads as broken.
//
// Not verifiable from a single still frame:
//   - Whether bars update live and smoothly.
//   - Whether an idle-looking core is truly idle or not yet sampled.
//
// Per-panel notes:
//   - On color panels load is encoded green→amber→red; on mono/grayscale panels
//     the same meaning falls back to fill length alone.
//   - Narrow or short panels (32x128 strips, 128x32 bars) show cores-bars as
//     unlabelled bars; combined-gauge omits its "CPU" caption when the hub is
//     too small for it.
package cpu
