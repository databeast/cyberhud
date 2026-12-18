// Package attract_waveform implements the "attract_waveform" display mode for
// the cyberHUD framework, rendering animated oscilloscope-style waveform traces
// across the panel. Traces morph between sine, sawtooth, and harmonic wave
// shapes with configurable amplitude, speed, and phosphor persistence trail.
//
// It is an attractkit mode (see display/modes/attractkit):
//
//   - source/ declares the mode's knobs (speed, density, amplitude, traces,
//     persistence, direction) as policykit keys.
//   - scene/ draws the traces as a pure function of the scene's time T (the
//     region clock at the speed knob). The phosphor trail is the sweeps of
//     the moments just past, redrawn each frame, each fainter by the
//     persistence's decay per frame tick over that time, so its length no
//     longer depends on the frame rate.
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
//	Name:        "Waveform"
//	Description: "Oscilloscope-style animated waveform traces with phosphor persistence."
//
// Class: attract/decorative
//
// The core fantasy: a window onto an UNKNOWN signal. The observer has no
// legend, no units, no idea what is being measured — only the trace — and the
// trace must carry the whole sense that "something is out there, being
// measured." The single most important property is therefore that it never
// looks twice-the-same: not a repeating tile within a frame, not a recurring
// pattern across frames. A guessable pattern collapses the illusion into "a
// computer drew a wave." Unpredictability is the feature.
//
// Implementation note (why it does not repeat): each trace is the sum of
// several sine partials at mutually-incommensurate (irrational-ratio)
// frequencies, so the composite is quasi-periodic — its true period is
// astronomically long and it never visibly repeats across the panel. A
// slow-wandering macro-envelope plus sparse transient "events" (bursts) give it
// dynamics (surges, lulls, jolts), and the redrawn sweeps of the moments just
// past carry the fading trail.
//
// Invariants (must hold — a usability defect if violated):
//   - The frame reads as a live oscilloscope signal: a restless trace sweeping
//     across the panel, not noise, not blank, not a single flat line.
//   - The trace does NOT visibly repeat within the frame — no row of identical
//     humps. One broad, irregular signal spans the sweep.
//   - At least two distinct traces, visually distinguishable (on color panels
//     by punchy phosphor hues — green/cyan/amber/magenta; on mono/grayscale by
//     shape and brightness).
//   - Traces use a meaningful fraction of the panel's amplitude and run the
//     full sweep, so it looks alive rather than a thin line hugging the center.
//   - A phosphor glow/bloom is visible around the trace on fast-refresh panels
//     (the beam reads as lit, not a hard vector stroke).
//
// Intentional (do NOT report as defects):
//   - Overlapping / crossing traces, dense tangles, bursts, traces touching the
//     panel edges. This is a live scope, not a tidy chart.
//   - Asymmetry and irregularity along the sweep — that IS the signal.
//   - On grayscale/mono panels the per-trace color coding collapses to
//     shades/white — color differentiation is not promised there.
//   - Lack of visible text, labels, grid or graticule — the mode is a bare,
//     unexplained window onto the signal by design.
//
// Not verifiable from a single still frame:
//   - The non-repetition ACROSS TIME and the moving phosphor-persistence trail.
//     A still can show one instant is not a repeating tile and that a static
//     glow exists; it cannot show the beam sweeping or the trail fading. The
//     living quality only fully exists on the device at ~30fps.
//
// Per-resolution notes:
//   - Landscape panels (w>h) such as 320x240 sweep horizontally; portrait
//     panels sweep vertically ("auto" direction keys off aspect ratio).
//   - Ultra-low-res panels (≤16x8 / ≤8x16) get calmer traces with a short trail.
//   - Slow-refresh panels render a single bold frozen slice of
//     the signal with no animation or glow by design.
package attract_waveform
