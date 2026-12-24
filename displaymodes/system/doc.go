// Package system implements the "system" display mode: an at-a-glance identity
// and health card for the host the cyberHUD is attached to (hostname, OS/arch,
// uptime, network addresses) in two sub-styles, default and compact, selected
// via the "system" command verb. Live CPU load lives in the separate cpu mode
// and the processes straining the system in the load mode.
//
// Identity fields come from the source package. Styles are registered in
// systemRegistry and dispatched by fitness through the shared style framework;
// each style's Build method owns only layout, reading a source.SystemSnapshot
// assembled per frame.
//
// # User Experience
//
// Promise (verbatim from the catalog registration in instance.go):
//
//	Title:   "System"
//	Summary: "Host, uptime, and IP address information."
//
// Class: informational. Function first — a user picks this to KNOW who and
// where their machine is at a glance. Appeal is a bonus, but this mode has a
// specific aesthetic birthright it should claim: it is a little glass cockpit
// for a computer, and the good version feels like a server-room status panel,
// not a text dump. Appeal here is earned by making data legible AT A GLANCE,
// not by decoration.
//
// The two sub-styles are not two copies of the same screen; each answers a
// different question, and each has a distinct "at its best":
//
//   - default — "Who and where is this box, and is it OK?" The identity card.
//     At its best: a clean stack — a prominent hostname, then OS/arch, uptime,
//     and each network address — anchored by a genuine HEALTH indicator the
//     eye lands on first. The status glyph should read unmistakably as a verdict
//     (a calm check when all is well, an alarmed mark when something is missing
//     or wrong), not as a stray character. Uptime should read as a badge of
//     reliability ("up 14d 3h"), the thing a sysadmin is quietly proud of.
//
//   - compact — "The one line I'd put on a tiny always-on strip." The name tag.
//     At its best: the single most identifying fact, dense and dignified, sized
//     to own a short status-bar panel (think a 1-2 row strip, not a full
//     portrait screen). Hostname plus primary address is the floor; if room
//     allows, a health dot earns its place. Compact should feel deliberately
//     minimal — a label you'd stick on the front of a rack unit — NOT a full
//     screen left 90% empty. Emptiness is the failure mode to design against.
//
// Invariants (must hold — a usability defect if violated):
//   - Text is legible with correct glyphs; no tofu, overlap, or clipping of the
//     values that carry meaning (an address, the uptime).
//   - The default status indicator reflects real health and is recognizable as a
//     status verdict, not ambiguous clutter.
//   - A style fills its panel proportionate to the information it carries; large
//     dead space on an informational screen reads as broken or half-loaded.
//
// Intentional (do NOT report as defects):
//   - compact deliberately shows very little; judged against a short strip, its
//     sparseness is the design (but see the emptiness caveat above when it is
//     rendered on a tall panel it was not meant to fill).
//   - A truncated address is acceptable when the panel is genuinely too narrow.
//
// Not verifiable from a single still frame:
//   - Whether uptime and addresses are current vs stale.
//
// Per-resolution notes:
//   - These styles are content layouts, not per-resolution variants; the same
//     style must behave on a short status strip and a tall portrait panel.
//   - Tall panels expose the sparse-readout failure mode (compact); wide/short
//     panels expose row-count and truncation limits in default.
package system
