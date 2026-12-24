// Package attract_selfdestruct is the Self-Destruct attract mode: a lockout, a countdown over a pulsing reactor, a timer going red, and an abort at 00:01.
//
// # User Experience
//
// A self-destruct sequence. Hazard stripes flash along the top and bottom as
// the lockout engages, then a timer starts at 00:30 over a reactor drawn as
// four rings pulsing outwards. As the count falls the rings pulse faster and
// shift from amber to red, the timer follows them into red, and under ten
// seconds its frame flashes and the status reads CORE OVERLOAD while the core
// temperature climbs. The timer reaches 00:01 and holds there. Then the abort is
// accepted: the stripes stop, the rings and the timer settle to green, the core
// cools, and the status reads SEQUENCE CANCELLED.
//
// A panel too small for text shows the reactor alone: rings pulsing faster and
// redder, a flashing border in the last seconds, then settling green.
//
// The scene runs for the policy's dwell, then leaves through a piece of
// old-screen theatre (a CRT tube switching off, a signal tearing apart, a
// dissolve) and comes back in through another, never the same twice running.
// While it plays it has a phosphor glow and colour fringes, CRT scanlines with
// a slow rolling band, and the signal glitches now and then. Slow panels show
// one still, at 00:01 with the core in overload.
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
package attract_selfdestruct
