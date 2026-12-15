package cyberhudd

import (
	"fmt"
	"log"
	"strings"

	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/coordinator"
	displaymodes "github.com/databeast/cyberhud/display/modes"
	// Mode self-registration via init().
	_ "github.com/databeast/cyberhud/display/modes/all"
	"github.com/databeast/cyberhud/hardware/panels"
)

// expectedModeIDs lists all mode IDs that must be registered after init().
var expectedModeIDs = []string{
	"menu",
	"dashboard",
	"stemma",
	"gpio",
	"storage",
	"system",
	"cpu",
	"load",
	"systemd",
	"clock",
	"ticker",
	"image",
	"usb",
	"serial",
	"launch",
	"schedule",
	"thermal",
	"gpio-control",
	"testpattern",
	"testfonts",
	"testicons",
	"testwidgets",
	"cycle",
	"attract_matrix",
	"zmq",
	"wifi",
	"qrcode",
	"attract_waveform",
	"attract_particles",
	"attract_plasma",
	"attract_popsquares",
	"attract_starfield",
	"attract_bokeh",
	"attract_cube",
	"attract_shapes",
	"attract_geometric",
	"attract_slogans",
	"attract_frontpanel",
	"attract_flythrough",
	"attract_biohazard",
	"attract_neonstreet",
	"attract_imin",
	"attract_biometric",
	"attract_punchtape",
	"attract_dronehud",
	"attract_icebreaker",
	"attract_skyline",
	"attract_netmap",
	"attract_popups",
	"attract_hexcrack",
	"attract_reels",
	"attract_terminal",
}

// validateModeRegistrations asserts that all 27 expected mode IDs are registered
// in the mode registry. It must be called after all init() functions have fired
// (i.e., from main or any function called from main). If any mode IDs are missing,
// it terminates the process with a descriptive error.
func validateModeRegistrations() {
	var missing []string
	for _, id := range expectedModeIDs {
		if !displaymodes.IsKnownInstance(id) {
			missing = append(missing, id)
		}
	}
	if len(missing) > 0 {
		log.Fatalf("startup validation failed: %d mode(s) not registered: %s",
			len(missing), fmt.Sprintf("%v", missing))
	}
}

func configureDisplayModes(state *coordinator.State, profile panels.Definition, inputEnabled bool) {
	if state == nil {
		return
	}
	boot := catalog.SystemdBootPolicy{}
	policy := catalog.StandardPolicy{}
	profile.InputEnabled = inputEnabled
	for i := range profile.Virtual {
		profile.Virtual[i].InputEnabled = inputEnabled
	}
	displays := panels.Displays(profile, policy)
	for i := range displays {
		if mode := boot.BootMode(displays[i].Index); mode != "" {
			displays[i].Modes = prependMode(mode, displays[i].Modes)
			displays[i].Default = mode
		}
	}
	state.ResetWithFallback(displays, "dashboard")
}

func prependMode(mode string, modes []string) []string {
	mode = strings.ToLower(strings.TrimSpace(mode))
	if mode == "" {
		out := make([]string, len(modes))
		copy(out, modes)
		return out
	}
	out := make([]string, 0, len(modes)+1)
	out = append(out, mode)
	for _, m := range modes {
		norm := strings.ToLower(strings.TrimSpace(m))
		if norm == "" || norm == mode {
			continue
		}
		out = append(out, norm)
	}
	return out
}
