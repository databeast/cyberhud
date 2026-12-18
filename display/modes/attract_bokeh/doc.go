// Package attract_bokeh implements the "attract_bokeh" display mode: soft
// out-of-focus light circles drifting gently across the panel with varying
// sizes, opacities and positions.
//
// The effect mimics bokeh photography: large translucent circles with radial
// gradient edges (full opacity at the centre, none at the rim) that overlap
// and blend into a dreamy, ambient field. Radii vary between 2% and 15% of the
// panel's shortest side, spread by size_variance.
//
// It is an attractkit mode (see display/modes/attractkit):
//
//   - source/ declares the mode's knobs (speed, density, size_variance,
//     saturation) as policykit keys.
//   - scene/ draws the circles as a pure function of the scene's time T (the
//     region clock at the speed knob) and seed: each circle's start, heading,
//     size, hue and opacity are hashed from its index, and it drifts in a
//     straight line, wrapping at the edges onto a fresh track.
//   - policy.go registers the mode with kit.NewMode: continuous play, every
//     kit effect off by default.
//   - styles/ holds one file per resolution, each style calling the shared
//     stageBuild engine; registry.go lists them in order.
//
// On 1-bit panels the circles are white gradients, left to the panel to
// threshold. A slow panel shows the circles at T=0.
package attract_bokeh
