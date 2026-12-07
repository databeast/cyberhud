// Package frameclock provides the animation clock display modes read when
// deciding whether to advance animation state.
//
// # What problem this solves
//
// Modes that animate gate advancement on elapsed time. Reading the wall clock
// for that has three problems. A snapshot test renders frames in a tight loop
// that completes in microseconds, so no gate ever elapses and every captured
// frame shows the un-advanced initial state. Animation speed cannot be
// changed at runtime. And package-level timing state is shared by every
// Region running the mode.
//
// # How it works
//
// Each Region owns a Clock (see clock.go) and injects it into the mode it
// hosts. The region renderer samples it once per render pass, so everything a
// mode computes in a frame agrees on one instant. A mode's speed policy sets
// the clock's speed. Snapshot tests give the region a manual clock and step
// it before each pass, so the production tick path advances on its own, as it
// does on hardware, deterministically and independent of machine speed.
//
// # Not for data
//
// A Clock measures animation time only. Real time of day (a clock face, a
// calendar's current event) comes from runtime/host.Now, and data samplers
// poll at real cadence regardless of animation speed.
package frameclock
