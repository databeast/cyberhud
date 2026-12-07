// Package attract_geometric implements the "attract_geometric" display mode for
// the cyberHUD framework: clusters of overlapping rectangles that fade in and
// out on independent sinusoidal cycles, a distance-based glow on the largest
// rectangle of each cluster, and drifting pseudocode text fragments.
//
// The effect is a port of the website's geometric background animation
// (website/src/animations/geometric/). The generation rules (cluster layout,
// anchor-point grid snapping, exponential size decay, fade formula, central
// zone cap) follow the TypeScript source; the drawing is done into an
// image.RGBA instead of a Canvas 2D context.
//
// # Package layout: who owns what
//
//   - source/ owns the data and the maths: types.go (clusters, rectangles,
//     fragments), cluster_gen.go (generation), fade.go and zone.go (opacity
//     rules), fragments.go (the text pool and scheduling), constants.go, and
//     policy.go (the Policy, its option metadata, normalization and
//     fingerprint). render.go rasterizes a set of clusters and fragments at an
//     instant into an image.RGBA.
//   - state.go owns time. The per-instance State embeds
//     displaymodes.Animation, so it reads only the region clock, and the speed
//     policy drives that clock through ApplySpeed. It advances the simulation
//     (cluster fade-in, rectangle replacement, fragment lifecycle, adaptive
//     cluster reduction in performance.go).
//   - render.go and slow.go own the mode lifecycle. BuildView renders the frame
//     (live on fast panels, a cached settled frame on slow panels), resolves
//     the style, and hands the style a source.GeometricFrame.
//   - styles/ owns placement only. A style receives the rendered frame and
//     places it on the panel. It never reads a clock and never touches the
//     simulation. Attract modes may use one parameterized style struct per
//     capability to cover many resolutions (see display/modes/CODINGSTYLE.md);
//     every style name is <capability>-<W>x<H>.
//   - cmd.go, snapshotter.go and policy.go wire the policy into the catalog,
//     the console command (cmdutil.CmdHandler) and policy persistence, so
//     `display attract_geometric key=value` works and is saved by
//     `freeze policy`. The option metadata and snapshot map come from
//     source.Policy itself.
//   - tick_rate.go registers a 33ms render cadence.
//
// # Panels of every kind
//
// Panel capability decides behavior: a fast panel animates; a slow (e-paper)
// panel gets one settled frame with every cluster fully faded in and no
// fragments, re-rendered only when the policy or the panel size changes.
// Panels with a shortest side under 80 pixels get no fragments, and panels of
// 16x8 or smaller have the policy tuned down (lowres.go). Rectangle and font
// sizes scale down on panels under 240 pixels (scale.go).
//
// # Policy
//
// speed scales the animation clock, density scales the cluster count,
// glow_intensity scales the glow on the largest rectangle of each cluster.
// fragment_rate is accepted, validated and persisted, but nothing reads it yet:
// fragment spawning uses the fixed MinSpawnInterval.
//
// # Tests and snapshots
//
// snapshot_test.go renders every registered style to a PNG and records GIFs
// for the standard animated styles. Slow styles render the settled frame.
package attract_geometric
