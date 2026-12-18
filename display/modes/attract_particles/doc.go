// Package attract_particles implements the "attract_particles" display mode:
// drifting firefly-like particles with independent motion, colour cycling and
// edge wrapping.
//
// The mode fills the panel with small filled circles, each drifting along its
// own heading at its own speed and wandering back and forth about its course,
// further the higher drift is. A firefly leaving one edge comes back in at the
// opposite one, and its hue turns at a rate set by glow. The count scales with
// panel area and density: clamp(area/512 × density, 4, 200).
//
// It is an attractkit mode (see display/modes/attractkit):
//
//   - source/ declares the mode's knobs (speed, density, drift, glow) as
//     policykit keys.
//   - scene/ draws the swarm as a pure function of the scene's time T (the
//     region clock at the speed knob) and seed: each firefly's start, heading,
//     speed, hue and wander are hashed from its index.
//   - policy.go registers the mode with kit.NewMode: continuous play, every
//     kit effect off by default.
//   - styles/ holds one file per resolution, each style calling the shared
//     stageBuild engine; registry.go lists them in order.
//
// A 1-bit panel draws the fireflies in one gray set by glow. A slow panel
// shows the swarm at T=0.
package attract_particles
