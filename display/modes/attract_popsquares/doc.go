// Package attract_popsquares implements the "attract_popsquares" display mode
// for the cyberHUD framework: a full-bleed grid of flat colour cells that sit
// at a calm base colour while a sparse scatter of cells gently pulses brighter
// and eases back, evoking a supercomputer idling. Inspired by the XScreenSaver
// "popsquares" hack.
//
// It is an attractkit mode (see display/modes/attractkit):
//
//   - source/ declares the mode's knobs (speed, grid_scale, pop_rate, warmth)
//     as policykit keys.
//   - scene/ draws the grid as a pure function of the scene's time T, which
//     is the region clock at the speed knob.
//   - policy.go registers the mode with kit.NewMode: continuous play, every
//     kit effect off by default.
//   - styles/ holds one file per resolution, each style calling the shared
//     stageBuild engine; registry.go lists them in order.
//
// The mode is purely pixel-based: no text, no fonts.
//
// # User Experience
//
// Promise (verbatim from the catalog registration in policy.go):
//
//	Name:        "Pop Squares"
//	Description: "A calm grid of color cells that gently pulse and fade — a supercomputer idling."
//
// Class: attract/decorative
//
// The fantasy: a vast machine AT REST. Banks of status cells, something always
// quietly ticking over somewhere, no urgency, no chaos — the ambient pulse of a
// system that is alive and waiting. You could watch it all day and it would
// never alarm you, but it never goes dead either. The craft is RESTRAINT: the
// temptation to make it flashy must be resisted, because flashy breaks the
// "idling" illusion. Calm is the product.
//
// Invariants (must hold — a usability defect if violated):
//   - A full-bleed grid of flat colour cells fills the panel edge to edge
//     (no borders, no gaps, no background showing through).
//   - The field is COHERENT: neighbouring cells are related in colour (a slow
//     drifting gradient), not random confetti — it reads as one system.
//   - Most cells rest at a calm, dim base colour; only a sparse minority are
//     lit brighter at any instant (the idle twinkle, not a light show).
//   - The default palette is cool/nominal (blue-teal-green) — the colour of a
//     machine at rest, not an alarm board.
//   - The twinkle does not fall into a visible repeating pattern: pulses are
//     scattered per-cell, not synchronised rows or marching diagonals.
//
// Intentional (do NOT report as defects):
//   - The calm, low-energy feel. Sparse activity is the point; "it's not very
//     busy" is success, not a defect.
//   - On grayscale/mono panels the hue collapses to brightness — colour
//     differentiation is not promised there.
//   - No text, labels, numbers, or icons — the mode is a bare ambient field.
//   - Partial cells at the right/bottom edge where the grid does not divide the
//     panel evenly.
//
// Not verifiable from a single still frame:
//   - The pulse-and-fade MOTION and the fact that the active cells change over
//     time without repeating. A still shows one instant: a calm field with a
//     few cells currently brighter than their neighbours. The living, breathing
//     quality only exists on the device at ~30fps.
//
// Per-resolution notes:
//   - Cell size scales with the panel's short edge and the grid_scale knob, so
//     the bank of squares stays legible from tiny OLEDs to large TFTs.
//   - Ultra-low-res panels (≤16x8 / ≤8x16) get fewer, slower pops so the grid
//     reads as calm rather than noisy.
//   - Slow-refresh panels render a single frozen calm frame
//     with a handful of cells lit, no animation.
package attract_popsquares
