// Package attract_orbital is the Orbital attract mode: a satellite's ground track across a dotted world map, a pass over a ground station, and a lock.
//
// # User Experience
//
// A tracking display. The world is a lattice of dots, land only. A satellite
// makes one revolution of an inclined orbit over the run, drawing its ground
// track behind it in bright dots with the rest of the orbit faint ahead of it,
// inside a ring that marks the area it can see. A ground station sits on the
// map. When the satellite comes within range the ring turns amber and the
// status reads AOS. Closer in, a line joins satellite and station inside
// blinking brackets, and the status reads LOCK ACQUIRED with the elevation and
// azimuth. The satellite then leaves range (LOS) and tracking resumes. The
// satellite's latitude, longitude and altitude read out beneath the map.
//
// A panel too small for text shows the map, the track and the station, with a
// blinking border at the lock.
//
// The scene runs for the policy's dwell, then leaves through a piece of
// old-screen theatre (a CRT tube switching off, a signal tearing apart, a
// dissolve) and comes back in through another, never the same twice running.
// While it plays it has a phosphor glow and colour fringes, CRT scanlines with
// a slow rolling band, and the signal glitches now and then. Slow panels show
// one still, at the lock.
//
// # Where things live
//
//   - scene/land.go: the world's land on a 3 degree grid, rasterized from
//     Natural Earth's public domain 110m land polygons.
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
package attract_orbital
