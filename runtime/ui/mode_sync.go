package ui

import (
	"log"
	"strings"

	displaymodes "github.com/databeast/cyberhud/display/modes"
	systemdmode "github.com/databeast/cyberhud/display/modes/systemd/source"
	"github.com/databeast/cyberhud/display/region"
)

// syncMode synchronizes the Region's active mode with coordinator.State.
// On each render tick, it compares the coordinator's desired mode with the Region's
// current mode. If they differ, it calls Region.SetMode to construct a fresh
// instance (cursor=0, topRow=0 inherently from fresh construction).
//
// While a reboot, power-off or halt is under way it forces the "systemd" mode
// on every region, which then shows what the host is doing.
//
// It also handles the systemd boot-mode transition: when the current mode is
// "systemd", multi-user.target has been reached and the boot hold has elapsed, it
// transitions to "dashboard".
//
// The passive normalization (menu → dashboard for panels without input) is applied
// before comparison.
func (rr *RegionRenderer) syncMode(r *region.Region) {
	currentMode := r.CurrentMode()

	// Shutdown takeover: while the host reboots, powers off or halts, every
	// region shows the systemd mode's shutdown stage. coordinator.State is left
	// alone, so the takeover is temporary on paper and final in practice.
	if systemdmode.PendingShutdown(r.Clock().Now()) != systemdmode.ShutdownNone {
		if currentMode != "systemd" {
			if err := r.SetMode("systemd"); err != nil {
				log.Printf("syncMode: shutdown takeover failed for region %q: %v", r.Name(), err)
			}
		}
		return
	}

	// Boot-mode transition: systemd → dashboard once multi-user has been reached
	// and the completed boot has been shown for systemdmode.BootHold.
	if currentMode == "systemd" && systemdmode.BootHandoffDue(r.Clock().Now()) {
		if err := r.SetMode("dashboard"); err != nil {
			log.Printf("syncMode: boot transition failed for region %q: %v", r.Name(), err)
		}
		// Also update coordinator.State to reflect the transition.
		if rr.modeState != nil {
			_, _ = rr.modeState.Set(0, "dashboard")
		}
		return
	}

	// If no coordinator.State is configured, nothing to sync.
	if rr.modeState == nil {
		return
	}

	// Read the desired mode from coordinator.State by region name.
	// Each region's name matches its corresponding panel name in coordinator.State
	// (e.g., "main", "left-aux", "right-aux" for multi-screen panels).
	// For single-screen panels where the region is named "default", fall back
	// to panel index 0.
	desiredMode := rr.modeState.CurrentModeByName(r.Name())
	if desiredMode == "" && !rr.modeState.HasRegionName(r.Name()) {
		// Fallback for single-screen panels: region name is "default" but
		// coordinator.State uses the panel product name. Use index 0. A region
		// that State does know by name and that has no mode (a blank region
		// from a sliced layout) must not borrow region 0's mode.
		desiredMode = rr.modeState.CurrentMode(0)
	}
	desiredMode = rr.normalizeMode(desiredMode)

	if desiredMode == "" || desiredMode == currentMode {
		return
	}

	// Mode differs — call Region.SetMode to construct a fresh instance.
	if err := r.SetMode(desiredMode); err != nil {
		log.Printf("syncMode: mode switch to %q failed for region %q: %v", desiredMode, r.Name(), err)
	}
}

// normalizeMode applies mode normalization rules:
// - Lowercases and trims whitespace
// - Converts "menu" to "dashboard" for passive (no-input) panels
// - Returns "" for unknown modes
func (rr *RegionRenderer) normalizeMode(mode string) string {
	mode = strings.ToLower(strings.TrimSpace(mode))
	if mode == "menu" && rr.inputMapper == nil {
		return "dashboard"
	}
	if !displaymodes.IsKnownInstance(mode) {
		return ""
	}
	return mode
}
