// Package runtime holds the small interfaces the runtime packages (ui,
// console) need from the rest of the program. The daemon implements them over
// the display modes, so the runtime never imports a mode.
package runtime

import (
	"time"

	"github.com/databeast/cyberhud/display/modeapi"
)

// HostLifecycle reports whether the host is shutting down. (The boot handoff
// is the boot mode's own decision; see modeapi.Successor.)
type HostLifecycle interface {
	// ShuttingDown reports whether a reboot, power-off or halt is under way.
	ShuttingDown(now time.Time) bool
}

// StemmaDevice is one STEMMA QT / QWIIC device the scanner knows about.
type StemmaDevice struct {
	Bus     string // bus identifier, e.g. "/dev/i2c-1"
	Name    string // human-readable name, or "unknown"
	Addr    uint16 // 7-bit I2C address
	Present bool   // detected on the last scan
}

// StemmaReader lists the STEMMA devices, sorted by bus and address. It
// returns nil when no scanner is running.
type StemmaReader interface {
	StemmaDevices() []StemmaDevice
}

// ModeControl moves the modes of the display's regions, addressed by index,
// for a display mode that drives other regions (cycle).
type ModeControl interface {
	// Modes returns the modes the region may show, or false for no such region.
	Modes(region int) ([]modeapi.ModeID, bool)
	// Current returns the region's mode, or the mode a pending change is
	// taking it to, so two moves in a row step from each other.
	Current(region int) modeapi.ModeID
	// Set moves the region to mode, without waiting, as a change a display
	// mode makes (modeapi.CauseMode).
	Set(region int, mode modeapi.ModeID) error
	// Sequencer returns the region's sequencer, or nil for none or no such
	// region.
	Sequencer(region int) modeapi.Sequencer
	// Follow installs s as the region's sequencer, replacing any other.
	Follow(region int, s modeapi.Sequencer)
}
