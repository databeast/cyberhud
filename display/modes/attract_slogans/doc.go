// Package attract_slogans is the slogans attract mode: retro-futurist one-liners
// set large over a rolling synthwave horizon, each arriving and leaving through
// a different piece of old-screen theatre.
//
// # User Experience
//
// One slogan at a time fills the middle of the panel, word-wrapped and set as
// large as the panel allows, shaded like an 80s chrome logo with a phosphor
// halo, a dark keyline and colour fringes, under CRT scanlines with a slow
// rolling band. Behind it, the horizon wallpaper: a perspective grid floor
// rolling toward the viewer under a striped sun.
//
// Each slogan arrives one way (resolving out of scrambled glyphs, typed out
// behind a block cursor, dissolving in, drawn in behind a scanning beam, a
// tube warming up from a dot, a neon tube striking, or tearing in through a
// breaking signal), is held long enough to read with the odd signal glitch,
// and leaves another way (dissolving, the tube switching off to a line and a
// dot, tearing apart, decaying back to scramble, or wiped by the beam).
// Consecutive slogans never repeat an entrance or exit.
//
// Panels trade effects for legibility: 1-bit panels draw in white with
// dithered fades and no tinted effects; slow (e-paper) panels show one still
// slogan at a time and change it at most every 30 seconds; panels too small
// for the slogan whole scroll it past as a marquee; panels under 48 pixels a
// side get the bare text.
//
// # Where things live
//
//   - source/: the slogan list and its ASCII normalization (slogans.go,
//     catalog.go), the policy with its effect switches (policy.go), and the
//     resolved frame a style draws from (data.go).
//   - animate.go: all timing. The animator picks the order and each slogan's
//     entrance and exit, and resolves every animated value from the region
//     clock's frame instant.
//   - render.go / instance.go: lifecycle, style resolution and the frame cache key.
//   - styles/: placement only. billboard.go fits and draws the slogan and runs
//     the frame's effects through the shared display/widgets/postfx package;
//     styles_<W>x<H>.go declare one style per panel and capability.
//   - policy.go / cmd.go: persistence and the command verb. The horizon is the
//     mode's wallpaper default (the shared "horizon" wallpaper type).
package attract_slogans
