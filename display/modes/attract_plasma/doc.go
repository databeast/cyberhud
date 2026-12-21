// Package attract_plasma implements the "attract_plasma" display mode: a
// lava-lamp plasma that morphs continuously across the whole panel.
//
// The pattern is a sum of four overlapping sine waves evaluated at every pixel,
// mapped through a palette that cycles at CycleRate; BlobScale sets their
// spatial frequency. Grayscale and 1-bit panels get it as luminance.
//
// It is an attractkit mode (see display/modes/attractkit):
//
//   - source/ declares the mode's knobs (speed, density, cycle_rate,
//     blob_scale) as policykit keys.
//   - scene/ draws the field as a pure function of the scene's time T, which
//     is the region clock at the speed knob, so a speed change never jumps
//     the picture.
//   - policy.go registers the mode with kit.NewMode: continuous play, every
//     kit effect (glitch, chroma, glow, scanlines, crt) off by default.
//   - styles/ holds one file per resolution, each style calling the shared
//     stageBuild engine; registry.go lists them in order.
//
// A slow panel shows the still at T=0.
package attract_plasma
