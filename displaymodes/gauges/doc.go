// Package gauges draws values the user's own scripts push: a printer's nozzle
// temperature, a battery's charge, a tank level. The HUD reads none of them
// itself. Each is one gauge, drawn in the type the user chose (a bar, a dial,
// a ring, a lamp, a bare number, a sparkline) in a grid the user can size.
//
// Pushing and configuring (cmd.go):
//
//   - "gauges set <payload>" replaces every gauge; an empty payload clears.
//   - "gauges update <payload>" replaces the gauges it names by label and adds
//     the rest, leaving the others, so a script pushes each reading as it
//     changes.
//   - "gauges get" prints the gauges as a payload.
//   - "gauges key=value" edits the policy.
//
// A payload is a number, a gauge object, an array of them, or
// {"gauges": [...]}. A gauge carries label, type, value, min, max, unit, the
// thresholds warn and crit (reached from below) and warn_low and crit_low
// (reached from above), accent and status. Anything the parser cannot read is
// an error naming the gauge; nothing is guessed.
//
// Where the pieces live:
//
//   - source/data.go parses a payload into Gauges. source/store.go holds them,
//     with each one's recent values for the sparkline type and the time it
//     was last pushed. The gauges are not saved: a value from before a restart
//     would be shown as current.
//   - source/view.go resolves the store against the policy and the clock into
//     source.View: ranges applied, thresholds judged into a Level, staleness
//     decided, the number written out. The mode decides all of that, so a
//     style only places what it is given.
//   - source/policy.go declares the policy once (policykit); policy.go and
//     cmd.go register it.
//   - registry.go lists a style for every panel capability and size, like the
//     cpu mode. styles/styles_<W>x<H>.go declare them, one file per size, and
//     each build function calls the shared engine, gaugeBuild
//     (styles/engine.go), which a panel can tune with Params or add to.
//   - styles/grid.go solves the grid; styles/tile.go draws one tile.
//
// What a tile draws, in order of what is dropped first when it is too small:
// the gauge's widget, its number, its label. Bars put the label and number on
// one row above the bar. Rings and arcs put the number inside the hole when it
// is big enough to read there.
//
// Panels that cannot show color draw every gauge in white. The thresholds
// show as ticks on the bar, and a gauge past one writes its number with a
// leading "!" (warning) or "!!" (critical).
package gauges
