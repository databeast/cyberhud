// Package qrcode implements the QR code display mode. It follows the
// structure of display/modes/systemd, the canonical example; each section
// below names the file that shows one part of it.
//
// # What the mode does
//
// The mode shows one labelled QR code at a time and cycles through the codes
// the user configured. A code is a label, a kind and the kind's fields. Fixed
// kinds (text, url, wifi, vcard, totp) build their payload from the fields.
// Auto kinds (host-url, host-wifi, host-ssh) read the device when shown.
//
// # Package layout: who owns what
//
//   - source/ owns data. kinds.go declares every kind, its fields and how it
//     builds its payload. host.go holds the device facts the auto kinds read,
//     behind replaceable functions so a test can script the device.
//     matrix.go turns a payload into a module matrix (github.com/boombuler/barcode/qr).
//     resolve.go turns a policy and an index into a Snapshot: the encoded
//     code, or a Notice when there is nothing to show. policy.go defines the
//     Policy and its options.
//   - instance.go owns which code is on show: a function of the region clock
//     and the dwell, moved by hand with the navigation actions. It reuses a
//     resolved frame for hostRefresh so auto kinds do not read the device on
//     every frame.
//   - styles/ owns placement only. qr.go is the shared engine; it receives
//     the encoded matrix and decides the pixels per module, the layout form
//     and the label font. It never reads a clock or the host.
//   - cmd.go, policy.go and instance.go wire the policy into the catalog, the
//     console command and policy persistence. The add, remove and clear
//     sub-verbs edit the code list and call cmdutil.OnApplied themselves,
//     because cmdutil.CmdHandler only does that for key=value edits.
//
// # Styles: one engine, one def and one function per panel
//
// Each supported resolution has its own file, styles/styles_<W>x<H>.go,
// declaring every capability at that size as a def with its own Params and
// build function. Each build function calls qrBuild first. A panel can be
// changed alone by tuning its Params (Form, Quiet, MaxLabelTier), adding its
// own calls after the engine, or ignoring the engine.
//
// # Panels of every kind
//
//   - The code is always black modules on a white quiet zone, on every panel,
//     because that is what a phone scanner reads.
//   - Slow panels never change code faster than
//     source.SlowPanelDwell, whatever the dwell option says.
//
// # Policy
//
// The style is chosen by fitness; the mode has no style option. dwell_ms is how
// long each code stays up.
// ec_level is the QR error-correction level. The code list is part of the
// policy and persists with `freeze policy`, but it is not an option: it is
// edited with `qrcode add|remove|clear`.
//
// # User Experience
//
// Promise (verbatim from catalog registration in instance.go):
//
//	Title:   "QR Code"
//	Summary: "Labelled QR codes for WiFi, links, contacts and this device, cycled in turn."
//
// Class: informational. The code must scan; the label says what it is.
//
// Invariants (must hold; a usability defect if violated):
//   - Every code is labelled, and the label is never cut or ellipsized. A
//     label too wide for a line wraps at spaces.
//   - Modules are whole-pixel squares, with a quiet zone of 4 modules (2 on a
//     panel too small for 4) on all sides.
//   - The code is dark on light, whatever the panel's theme.
//   - With nothing configured, or when a code cannot be built (not on WiFi,
//     no address), the panel says so in text instead of showing a stale or
//     empty code.
//
// Intentional (do NOT report as defects):
//   - The code area is a bright white square on a dark panel.
//   - On a very small panel the code is drawn without its label.
//   - A long payload or a high ec_level draws a denser, smaller code.
//
// Not verifiable from a single still frame:
//   - The cycle between codes, and that a phone can scan the code.
//
// Per-resolution notes:
//   - Panels under about 30 pixels on their shorter side cannot hold even a
//     version 1 code (21 modules plus quiet zone); the mode shows "(too small)".
package qrcode
