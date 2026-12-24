// Package attract_circuit is the Circuit Growth attract mode: copper traces grow across a circuit board, branch and light up with pulses.
//
// # User Experience
//
// Copper traces grow across a dark board from a few seed pads, running
// straight and jogging at 45 degrees the way a PCB router lays them, forking
// now and then and ending in pads. Freshly laid copper glows amber. Once the
// board has grown, pulses of light run outward along the traces from the seed
// pads, splitting at every fork, and keep running for as long as the run holds.
//
// The scene runs for the policy's dwell, then leaves through a piece of
// old-screen theatre (a CRT tube switching off, a signal tearing apart, a
// dissolve) and a new board grows after it, never the same twice. Slow panels
// show one still of a grown board with a pulse in flight.
//
// # Where things live
//
//   - scene/: the scene itself. board.go grows the traces on a grid as a pure
//     function of the grid size and the run's seed; scene.go draws what time
//     has reached of them onto a two-layer canvas from the shared attractkit
//     toolkit.
//   - mode.go: the registration. attractkit.NewMode owns everything generic:
//     the policy and its options, the command verb, persistence and all
//     timing (the toolkit's Animator).
//   - registry.go, styles/: per-panel placement. Each panel's styles_WxH.go
//     holds its own declarations and build functions, which run the toolkit's
//     Stage engine over the scene.
package attract_circuit
