// Package bluetooth implements the bluetooth display mode: the host's paired
// Bluetooth devices, which the panel's buttons connect and disconnect.
// Structure follows the systemd mode, the canonical example of a cyberHUD
// display mode, and the list follows the menu mode's.
//
// # What the mode does
//
// The mode lists every device paired with the host's first Bluetooth
// adapter, read from BlueZ over the system bus (runtime/host.Bluetooth):
// connected devices first, then the rest, each group by name. A connected
// device shows its charge when it reports one. Select connects the selected
// device, or disconnects it when it is connected; next and previous item move
// the selection. While the adapter is off, the first row offers to turn it
// on.
//
// The panel is the only input a headless deck may have, so everything is
// done from its buttons: no step needs a shell.
//
// # Package layout: who owns what
//
//   - source/ owns data. reader.go keeps the latest reading of the host,
//     polled in the background; entries.go turns a reading into the rows and
//     what each one does; jobs.go runs the actions off the render goroutine,
//     because connecting a device takes seconds; colors.go picks each row's
//     color by panel capability; data.go is the Snapshot handed to styles.
//   - instance.go owns the mode lifecycle: the factory and catalog
//     registrations, and the per-region instance holding the selection,
//     clamped to the rows the panel shows.
//   - actions.go owns input. Invoke moves the selection or starts the
//     selected row's action through runtime/host.
//   - policy.go declares the policy with policykit, which gives the mode its
//     console command and policy persistence.
//   - render.go resolves the style for the panel and builds the view.
//   - registry.go lists every style. Registration order is the default and
//     the fitness tie-break, so keep it stable.
//   - styles/ owns placement only. A style receives the snapshot and decides
//     where rows go. It reads no policy and no clock.
//
// # Privilege
//
// The daemon runs as the unprivileged cyberhud account. Reading BlueZ is
// always allowed; connecting, disconnecting and powering the adapter are
// allowed only when the admin allowed Bluetooth control at install time
// (debconf cyberhud/bluetooth-control), which installs the matching system
// bus policy as /etc/dbus-1/system.d/cyberhud-bluetooth.conf. Without it, an
// action's row reports that it failed.
//
// # User Experience
//
// Promise (verbatim from catalog registration in instance.go):
//
//	Title:   "Bluetooth"
//	Summary: "Paired Bluetooth devices with their connection state and battery, connected or disconnected from the panel's buttons."
//
// Class: informational and interactive.
//
// Invariants (must hold; a usability defect if violated):
//   - Every paired device that fits is shown with a state lamp that tells
//     its state without relying on color: lit when connected, an outline
//     when not.
//   - A connected device that reports its charge shows it as a battery bar
//     at the row's right edge.
//   - Every row is drawn in the same face.
//   - A host with no adapter, or no paired devices, says so in one row.
//
// Intentional (do NOT report as defects):
//   - Panels too short for three 24px icon rows drop the kind icons; panels
//     too small for text show only the selected device's lamp.
//   - Devices not connected are gray on color and grayscale panels.
//   - Battery bars turn amber at 20% charge and red at 10% on color panels.
//   - Non-ASCII characters in device names show as '?'.
//
// Not verifiable from a single still frame:
//   - The blinking amber lamp while a connect or disconnect runs (steady on
//     slow panels), and the failure report, which clears when the selection
//     moves.
package bluetooth
