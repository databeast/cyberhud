// Package attract_post is the Boot POST attract mode: a BIOS power-on self test counting memory, probing devices, beeping and starting the loader.
//
// # User Experience
//
// A firmware power-on screen: a banner and processor line, then a memory test
// counting up in place until it reads OK, then a roll call of devices, each
// printing dots while it is probed and then its answer (an empty slot reads
// NONE). A beep follows, then the loader: booting from the disk, loading, and
// starting the system. On a panel too short for all of it the screen scrolls,
// newest line last, with a blinking cursor after it.
//
// A panel too small for text plays the same sequence as lights: memory cells
// lighting at random as they are tested, a bottom row of lamps answering one
// by one, a flash for the beep, then every cell going green.
//
// The scene runs for the policy's dwell, then leaves through a piece of
// old-screen theatre (a CRT tube switching off, a signal tearing apart, a
// dissolve) and comes back in through another, never the same twice running.
// While it plays it has a phosphor glow and colour fringes, CRT scanlines with
// a slow rolling band, and the signal glitches now and then. Slow panels show
// one still, with every device answered.
//
// # Where things live
//
//   - scene/machine.go: what the machine reports (banner, CPU, memory, devices).
//     It is fiction today and is the one place real host facts would replace.
//   - scene/scene.go: the scene itself. A pure function of how far through its
//     run it is, drawn onto a two-layer canvas from the shared attractkit
//     toolkit.
//   - mode.go: the registration. attractkit.NewMode owns everything generic:
//     the policy and its options, the command verb, persistence and all
//     timing (the toolkit's Animator).
//   - registry.go, styles/: per-panel placement. Each panel's styles_WxH.go
//     holds its own declarations and build functions; they run the toolkit's
//     Stage engine, which draws the scene at the panel's size, composes the
//     glow and colour fringes, and runs the frame's tear, fade and CRT
//     collapse over it.
package attract_post
