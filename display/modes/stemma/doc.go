// Package stemma implements the STEMMA QT / QWIIC display mode: a live
// inventory of the I2C devices on the Adafruit Cyberdeck HAT's connectors. It
// follows the structure of display/modes/systemd, the canonical example of a
// cyberHUD display mode; each section below names the file that shows one
// part of it.
//
// # What the mode does
//
// A background scanner probes every address on the configured I2C buses and
// remembers each device it has seen, marking it present or absent as scans
// come and go. The mode shows that inventory: one row per device with a status
// icon, bus, address and name, or a one-line count of how many answered.
//
// # Package layout: who owns what
//
// The mode is split by responsibility, and each layer may only do its own job:
//
//   - source/ owns data. scanner.go probes the buses and keeps the device
//     list in a stable (bus, address) order; devices.go names well-known
//     addresses. shared_scanner.go owns the one scanner a process can have:
//     every region showing the mode shares it (Acquire / Release), it runs
//     only while some region is active, and the console reads it through
//     Current. data.go turns a device list into a Snapshot: for each device
//     its row text (most detailed first), color, status icon and sprite label,
//     plus the counts. policy.go defines the Policy and its options metadata.
//   - render.go and instance.go own the mode lifecycle: hold the scanner
//     between Activate and Deactivate, resolve a Snapshot, resolve the style,
//     build, and fingerprint the device list for the render cache key. The
//     mode has no animation, so it has no tick rate and no clock.
//   - styles/ owns placement only. A style receives a fully resolved Snapshot
//     and decides where things go and how big they are. It never touches a
//     Device and never decides what a row says.
//   - cmd.go, policy.go and instance.go wire the policy into the catalog, the
//     console command (cmdutil.CmdHandler), and policy persistence (a
//     registered snapshotter), so `display stemma substyle=...` works and is
//     saved by `freeze policy`.
//
// # Styles: one engine per layout, one def and one function per panel
//
// styles/ holds three layout engines, each a function of the Snapshot:
// listBuild (one row per device with a status icon, centered as a block),
// summaryBuild (one centered line counting the devices that answered) and
// posterBuild (a header over a centered list, used by the 800x480 mono
// e-paper style). The list and summary share the row solver in place.go:
// they take the largest font tier, up to the style's Params.MaxTier, at which
// the content fits.
//
// Each supported resolution has its own file, styles/styles_<W>x<H>.go,
// declaring every panel at that size as its own def with its own Params and
// its own build function. Each build function calls an engine first and
// returns its view; that is the default, not a requirement. A panel can be
// changed alone by tuning its Params, adding calls after the engine, or
// ignoring the engines and laying itself out from scratch (see
// styles/styles_pattern.go). registry.go registers every def, and styles.go
// checks every registered name against the <capability>-<W>x<H> pattern at
// startup.
//
// Some panels also register a variant, named with a suffix: the -compact
// styles of the 128x32 and 128x64 panels show only the device count. A
// variant is registered after the plain style it belongs to, so automatic
// selection keeps preferring the list.
//
// # Policy
//
// style picks a style by name (empty means fitness-based selection).
//
// # Tests and snapshots
//
// snapshot_test.go renders every registered style to a PNG from a fixed set
// of devices. tests/ checks the scanner lifecycle, device order, the Snapshot
// rows, the command, the policy round trip and the view contracts.
//
// # User Experience
//
// Promise (verbatim from catalog registration in instance.go):
//
//	Name:        "STEMMA"
//	Description: "Detected STEMMA QT / QWIIC device list or compact device summary."
//
// Class: informational. The rows are the information; the status icon and row
// color carry presence.
//
// Invariants (must hold; a usability defect if violated):
//   - Every device the scanner knows is shown while it fits, in the same
//     order on every frame, and a device that stopped answering stays listed
//     as absent rather than vanishing.
//   - No row is ellipsized. The list and the summary use the largest font at
//     which every row fits the panel; a row too wide gives up its bus label,
//     then its address, then shortens its name to the chip, before anything is
//     clipped. Only when no font fits is the smallest used and a row clipped.
//   - The list is one block centered on the panel, with the status icons
//     centered in their rows, not stranded at the top.
//   - Presence is not carried by color alone: each row has a status icon
//     (check or error), and a row without one starts with a plain "+" or "-".
//   - Row text is ASCII. The panel fonts have no check or cross glyph, so the
//     source never emits one.
//   - Row text is legible on every panel. Color panels draw present rows green
//     and absent rows red; grayscale panels draw present white and absent
//     mid-gray; 1-bit panels draw every row white, because the green and red
//     both fall below the 1-bit threshold and would draw as black.
//   - With nothing found, the panel says so ("(no devices found)").
//
// Intentional (do NOT report as defects):
//   - The compact variants show only a count, such as "3/5 present".
//   - Panels with more devices than rows show the first rows that fit.
//   - Panels on mono and grayscale hardware have no red or green.
//   - Devices at addresses the mode does not know are named "unknown".
//
// Not verifiable from a single still frame:
//   - Devices appearing and disappearing as the scanner re-scans.
package stemma
