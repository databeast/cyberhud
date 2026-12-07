// Package attract_biometric is the Biometric attract mode: a retinal scan that fails once with NO MATCH, then confirms the identity.
//
// # User Experience
//
// A retinal scan: a beam sweeps an iris while a read-out ring fills. The first read comes back NO MATCH, the second confirms the identity.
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
package attract_biometric
