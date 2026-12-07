// Package attract_dronehud is the Drone HUD attract mode: a night-vision drone view with a compass ribbon, ladders and a reticle locking onto a target.
//
// # User Experience
//
// A drone's night-vision view: contour lines sliding past, a compass ribbon and altitude and speed ladders, tracked boxes drifting about, and a reticle that drags itself onto one of them and locks.
//
// The scene runs for the policy's dwell, then leaves through a piece of
// old-screen theatre (a CRT tube switching off, a signal tearing apart, a
// dissolve) and comes back in through another, never the same twice running.
// While it plays it has a phosphor glow and colour fringes, CRT scanlines with
// a slow rolling band, and the signal glitches now and then. Slow panels show
// one still, at the scene's best moment.
//
// # Where things live
//
//   - scene/: the scene itself. A pure function of how far through its run it
//     is, drawn onto a two-layer canvas from the shared attractkit toolkit.
//   - mode.go: the registration. attractkit.NewMode owns everything generic:
//     the policy and its options, the command verb, persistence, the frame
//     cache key and all timing (the toolkit's Animator).
//   - registry.go, styles/: per-panel placement. Each panel's styles_WxH.go
//     holds its own declarations and build functions; stageBuild runs the
//     toolkit's Stage engine, which draws the scene at the panel's size,
//     composes the glow and colour fringes, and runs the frame's tear, fade and
//     CRT collapse over it.
package attract_dronehud
