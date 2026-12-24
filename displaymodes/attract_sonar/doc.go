// Package attract_sonar is the Sonar attract mode: a round scope with a sweep arm that lights contacts as it crosses them, then locks a target.
//
// # User Experience
//
// A sonar scope: range rings, a crosshair and compass ticks, and a sweep arm
// turning clockwise with a fading wake behind it. The scope starts empty. Each
// contact appears as the arm first crosses it, lights, and fades until the arm
// comes round again. The header counts contacts and, on a wide panel, a list
// beside the scope gives each one's bearing and range. Partway through, the
// closest-approaching contact is locked: it turns red inside blinking brackets
// and the footer reads out its bearing and range.
//
// The scene runs for the policy's dwell, then leaves through a piece of
// old-screen theatre (a CRT tube switching off, a signal tearing apart, a
// dissolve) and comes back in through another, never the same twice running.
// While it plays it has a phosphor glow and colour fringes, CRT scanlines with
// a slow rolling band, and the signal glitches now and then. Slow panels show
// one still, with the target locked.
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
package attract_sonar
