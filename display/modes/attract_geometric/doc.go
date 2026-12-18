// Package attract_geometric implements the "attract_geometric" display mode:
// clusters of overlapping rectangles that fade in and out on independent
// sinusoidal cycles, a distance-based glow on the largest rectangle of each
// cluster, and drifting pseudocode text fragments.
//
// The effect is a port of the website's geometric background animation
// (website/src/animations/geometric/). The generation rules (cluster layout,
// anchor-point grid snapping, exponential size decay, fade formula, central
// zone cap) follow the TypeScript source; the drawing is done into an
// image.RGBA instead of a Canvas 2D context.
//
// # Package layout: who owns what
//
// It is an attractkit mode (see display/modes/attractkit):
//
//   - source/ owns the data and the maths: types.go (clusters, rectangles,
//     fragments), cluster_gen.go (generation), fade.go and zone.go (opacity
//     rules), fragments.go (the text pool and fragment opacity),
//     constants.go, and policy.go (the knobs as policykit keys). render.go
//     rasterizes a set of clusters and fragments at an instant.
//   - scene/ is the effect as a pure function of the scene's time T (the
//     region clock at the speed knob) and seed. The clusters are laid out
//     from the seed and the panel; a rectangle is replaced each time it fades
//     out completely, by one hashed from its place and generation; fragments
//     come on a schedule of slots.
//   - policy.go registers the mode with kit.NewMode: continuous play, every
//     kit effect off by default.
//   - styles/ holds one file per resolution, each style calling the shared
//     stageBuild engine; registry.go lists them in order.
//
// # Panels of every kind
//
// A fast panel animates; a slow (e-paper) panel gets one settled frame with
// every cluster fully faded in and no fragments. Panels with a shortest side
// under 80 pixels get no fragments, and panels of 16x8 or smaller have the
// knobs tuned down. Rectangle and font sizes scale down on panels under 240
// pixels.
//
// # Policy
//
// speed scales the animation clock, density scales the cluster count,
// glow_intensity scales the glow on the largest rectangle of each cluster, and
// fragment_rate scales how often fragments come: one slot every three seconds
// at 1, none at 0.
//
// # Tests and snapshots
//
// snapshot_test.go renders every registered style to a PNG and records GIFs
// for the standard animated styles. Slow styles render the settled frame.
package attract_geometric
