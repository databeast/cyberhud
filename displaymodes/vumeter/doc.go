// Package vumeter implements the "vumeter" display mode: a live level meter
// for the audio the host is playing.
//
// Levels come from runtime/audio, a small PulseAudio native-protocol client
// that asks the server for a peak-detect stream on the default output's
// monitor, so the server reduces the audio to a few peak values per second.
// source/ owns the connection lifecycle: Activate starts a background loop
// that keeps a meter open (and reopens it after the server goes away or was
// not there to begin with), Deactivate stops it. Rendering only reads the
// latest peak per channel, so the frame rate never touches the audio server.
//
// The mode, not the styles, decides what the readings mean. ballistics.go
// scales a linear peak onto a decibel meter, smooths it (fast attack, slow
// release) and keeps a peak-hold marker, all as a pure function of the
// readings and the region clock, and hands the styles finished channels
// (source.Snapshot). A style only places them.
//
// Styles are registered per panel in vumeterRegistry (registry.go). Each
// panel has a plain style (e.g. "color-fast-240x240") that draws segmented
// LEDs, plus the "bar" and "needle" sub-styles ("color-fast-240x240-bar").
// The engines are styles/bars.go (segmentsBuild and barBuild, on the
// progressbar widget) and styles/needle.go (needleBuild, an arc whose
// markers are the needle).
//
// # User Experience
//
// Promise (verbatim from the catalog registration in instance.go):
//
//	Title:   "VU Meter"
//	Summary: "Live output level meter: segmented LEDs, bar or needle."
//
// Class: informational and decorative. A user picks this to see the sound,
// and to enjoy it.
//
// At its best: the meter feels alive. It leaps up with a beat and settles
// slowly, a peak marker hangs above it and drops, and the colors climb from
// green through amber to red as the music gets loud. Left and right are
// separate. With nothing playing it rests empty, calm, not broken. A meter
// that jitters unreadably, never moves, or sticks at full is a defect.
//
// Invariants (must hold, a usability defect if violated):
//   - Every channel the server reports has a meter; none is cut off.
//   - Labels are shown only when they fit, never clipped.
//   - With no audio server the panel says so in words ("NO AUDIO SERVER", or
//     a shorter form on narrow panels), never a blank or frozen meter.
//   - Silence reads as an empty meter, not an error.
//
// Not verifiable from a single still frame:
//   - The smoothing, peak hold and decay: a still shows the level only.
//   - Whether the meter follows what is actually playing.
//
// Per-panel notes:
//   - Color panels show green, amber and red zones; 1-bit panels draw white
//     and carry the level in the lit length alone.
//   - Tall narrow panels draw vertical bars side by side; others stack
//     horizontal bars.
//   - Slow (e-paper) panels draw the reading as it is at each refresh, with
//     no smoothing or peak hold.
package vumeter
