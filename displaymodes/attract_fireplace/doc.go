// Package attract_fireplace implements the "attract_fireplace" display mode: a
// roaring fire that fills the panel, builds from embers to a full blaze and
// dies back, endlessly.
//
// The flames are rising fractal noise, warped sideways by a slower noise field
// so the tongues curl and lick, shaped by a flame profile that is tallest in
// the middle, and colored through a heat ramp from dark red through orange and
// yellow to a white-hot core. A grayscale panel gets the ramp as luminance; a
// 1-bit panel gets the heat as an ordered dither. Heat is evaluated once per
// cell, and each style picks its own cell size so a large panel stays cheap.
//
// It is an attractkit mode (see displaymodes/attractkit):
//
//   - source/ declares the mode's knobs (speed, intensity, cycle) as
//     policykit keys.
//   - scene/ draws the field as a pure function of the scene's time T, which
//     is the region clock at the speed knob, so a speed change never jumps
//     the picture.
//   - policy.go registers the mode with kit.NewMode: continuous play, every
//     kit effect off by default.
//   - styles/ holds one file per resolution, each style calling the shared
//     stageBuild engine with its cell size; registry.go lists them in order.
//
// # User Experience
//
// A fire fills the whole panel. It starts well alight and builds to a roar over
// about half a minute, then settles back toward embers and builds again, a full
// cycle every 90 seconds by default. A slow panel shows the fire at its peak.
package attract_fireplace
