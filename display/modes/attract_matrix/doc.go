// Package attract_matrix implements the "attract_matrix" display mode: the
// "digital rain" effect from The Matrix (1999).
//
// Vertical columns of falling characters tile the panel, each at its own
// speed, with a trail that fades from a bright white-green lead through dark
// green to black. Characters come from the matrix-code bitmap family, which
// includes a compact 10x10 variant for small panels. Over a 45-second cycle
// the rain swells from sparse, slow and short-trailed to full, fast and long,
// with a "CYBERHUD" splash at the peak, then tapers back.
//
// It is an attractkit mode (see display/modes/attractkit):
//
//   - source/ declares the mode's knobs (min_speed, max_speed, trail_length,
//     density, show_background) as policykit keys, and holds the font
//     resolution, trail colours, splash and character pool.
//   - scene/ draws the rain as a pure function of the scene's time T and
//     seed: the cycle's intensity and the distance the rain has fallen are
//     closed-form in T, columns switch on in a fixed order as density rises,
//     and each cell's glyph is hashed from its place and a tenth of a second.
//   - policy.go registers the mode with kit.NewMode: continuous play, every
//     kit effect off by default.
//   - styles/ holds one file per resolution, each style calling the shared
//     stageBuild engine, which resolves the faces from the panel's font
//     catalog; registry.go lists them in order.
//
// A panel of a few pixels gets a sparse pixel rain instead of glyphs. A slow
// panel shows the rain frozen at the start of its cycle.
package attract_matrix
