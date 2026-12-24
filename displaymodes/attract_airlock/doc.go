// Package attract_airlock is the Airlock attract mode: an airlock cycle where the pressure drops to nothing and the outer door slides open on the stars.
//
// # User Experience
//
// An airlock cycle. The inner door seals, then the pump starts and a row of
// segments drains while the pressure readout counts down from 101 kPa and the
// status lamp flashes red. At zero pressure the lamp goes green and the status
// reads PRESSURE EQUAL. The outer door then slides open, two hazard-striped
// leaves parting on a field of twinkling stars. A wide panel lists the lock's
// checks beside the door: inner door, pump, oxygen, outer door.
//
// A panel too small for text shows the door, the lamp and the pressure segments.
//
// The scene runs for the policy's dwell, then leaves through a piece of
// old-screen theatre (a CRT tube switching off, a signal tearing apart, a
// dissolve) and comes back in through another, never the same twice running.
// While it plays it has a phosphor glow and colour fringes, CRT scanlines with
// a slow rolling band, and the signal glitches now and then. Slow panels show
// one still, with the outer door open.
//
// # Where things live
//
//   - scene/: the scene itself. A pure function of how far through its run it
//     is, drawn onto a two-layer canvas from the shared attractkit toolkit.
//   - mode.go: the registration. attractkit.NewMode owns everything generic:
//     the policy and its options, the command verb, persistence and all
//     timing (the toolkit's Animator).
//   - registry.go, styles/: per-panel placement. Each panel's styles_WxH.go
//     holds its own declarations and build functions; they run the toolkit's
//     Stage engine, which draws the scene at the panel's size, composes the
//     glow and colour fringes, and runs the frame's tear, fade and CRT
//     collapse over it.
package attract_airlock
