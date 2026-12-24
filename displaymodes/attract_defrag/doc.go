// Package attract_defrag is the Defrag attract mode: a disk defragmenter packing a grid of blocks to the front while its progress bar fills.
//
// # User Experience
//
// A disk defragmenter in the classic style: a grid of blocks, some free, some
// in place in blue, some fragmented in red. One block at a time is read from
// the back of the disk, flashing white, and written into a gap near the front,
// flashing again, so the moves land all over the grid. In-place blocks are
// verified here and there and turn green. A header tracks the pass through
// ANALYZING, DEFRAGMENTING and COMPLETE with a percentage, and a legend names
// the colors where the panel has room.
//
// The scene runs for the policy's dwell, then leaves through a piece of
// old-screen theatre (a CRT tube switching off, a signal tearing apart, a
// dissolve) and comes back in through another, never the same twice running.
// While it plays it has a phosphor glow and colour fringes, CRT scanlines with
// a slow rolling band, and the signal glitches now and then. Slow panels show
// one still, halfway through the pass.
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
package attract_defrag
