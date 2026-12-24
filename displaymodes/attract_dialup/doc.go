// Package attract_dialup is the Dial-Up attract mode: a modem handshake drawn as a scrolling spectrogram above a stage log that ends in CONNECTED.
//
// # User Experience
//
// A modem call. A spectrogram scrolls past with the call's sounds as bright
// lines: the dial tone, the DTMF pairs of each digit dialled, the answer tone,
// then the handshake's screech spreading until it fills the band, and finally
// two quiet carrier lines. Beneath it a log lists the stages in turn (reset,
// dial, answer, the V.34 training phases, rate, error control), each printing
// dots while it runs and its result when done. When the link comes up the word
// CONNECTED appears over the spectrogram in a blinking frame, with the rate.
//
// A panel too small for text shows the spectrogram alone, with a blinking
// border once connected.
//
// The scene runs for the policy's dwell, then leaves through a piece of
// old-screen theatre (a CRT tube switching off, a signal tearing apart, a
// dissolve) and comes back in through another, never the same twice running.
// While it plays it has a phosphor glow and colour fringes, CRT scanlines with
// a slow rolling band, and the signal glitches now and then. Slow panels show
// one still, just after the link comes up.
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
package attract_dialup
