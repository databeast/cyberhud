// Package attract_seismograph is the Seismograph attract mode: a paper strip trace that sits quiet, shivers with a P-wave, then takes the S-wave and settles on a magnitude.
//
// # User Experience
//
// A seismograph recording on scrolling paper: one trace, or three channels on a
// tall enough panel, drawn out to a glowing pen at the right edge. The paper
// ticks off seconds. The trace idles on faint ground noise, shivers with a
// small fast P-wave, then the S-wave arrives and swings it against its limits
// while the status line blinks and the border flashes. The wave dies away, the
// magnitude settles, and the event is logged.
//
// The scene runs for the policy's dwell, then leaves through a piece of
// old-screen theatre (a CRT tube switching off, a signal tearing apart, a
// dissolve) and comes back in through another, never the same twice running.
// While it plays it has a phosphor glow and colour fringes, CRT scanlines with
// a slow rolling band, and the signal glitches now and then. Slow panels show
// one still, at the S-wave's first swing.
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
package attract_seismograph
