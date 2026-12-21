// Package attract_shapes implements the "attract_shapes" display mode: regular
// polygons scattered across the panel, each turning steadily and pulsing in
// size.
//
// It is an attractkit mode (see display/modes/attractkit):
//
//   - source/ declares the mode's knobs (speed, density, shape_count,
//     pulse_rate, complexity) as policykit keys.
//   - scene/ draws the shapes as a pure function of the scene's time T (the
//     region clock at the speed knob) and seed: each shape's place, size and
//     hue are hashed from its index, so changing the count adds or removes
//     shapes without moving the rest, and complexity applies at once.
//   - policy.go registers the mode with kit.NewMode: continuous play, every
//     kit effect off by default.
//   - styles/ holds one file per resolution, each style calling the shared
//     stageBuild engine; registry.go lists them in order.
//
// A colour panel fills the polygons translucent with a lighter outline; a
// 1-bit panel draws outlines only. A slow panel shows the shapes at T=0.
package attract_shapes
