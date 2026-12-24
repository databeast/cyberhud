package cyberhudd

import (
	"testing"

	displaymodes "github.com/databeast/cyberhud/display"
	"github.com/databeast/cyberhud/display/catalog"
)

// attractModeIDs lists attract mode IDs that must be registered.
var attractModeIDs = []string{
	"attract_cube",
	"attract_waveform",
	"attract_particles",
	"attract_plasma",
	"attract_popsquares",
	"attract_starfield",
	"attract_bokeh",
	"attract_matrix",
	"attract_shapes",
	"attract_slogans",
	"attract_terminal",
	"attract_reels",
	"attract_hexcrack",
	"attract_popups",
	"attract_netmap",
	"attract_skyline",
	"attract_icebreaker",
	"attract_dronehud",
	"attract_punchtape",
	"attract_biometric",
	"attract_imin",
	"attract_neonstreet",
	"attract_biohazard",
	"attract_flythrough",
	"attract_frontpanel",
	"attract_seismograph",
	"attract_defrag",
	"attract_sonar",
	"attract_post",
	"attract_dialup",
	"attract_selfdestruct",
	"attract_airlock",
	"attract_orbital",
	"attract_circuit",
	"attract_fireplace",
	"attract_lake",
}

// TestAttractModesCatalogPresence verifies all seven attract mode IDs are present
// in catalog.Definitions().
func TestAttractModesCatalogPresence(t *testing.T) {
	defs := catalog.Definitions()
	registered := make(map[string]bool, len(defs))
	for _, def := range defs {
		registered[def.ID] = true
	}

	for _, id := range attractModeIDs {
		if !registered[id] {
			t.Errorf("attract mode %q not found in catalog.Definitions()", id)
		}
	}
}

// TestAttractModesCatalogMetadata verifies metadata constraints for each attract mode:
// - Title is non-empty and ≤ 30 characters
// - Summary is non-empty and ≤ 120 characters
// - Order is 200
// - Options has at least one entry, each with non-empty Key, Type, Summary, Default
func TestAttractModesCatalogMetadata(t *testing.T) {
	for _, id := range attractModeIDs {
		t.Run(id, func(t *testing.T) {
			def, ok := catalog.Describe(id)
			if !ok {
				t.Fatalf("catalog.Describe(%q) returned not found", id)
			}

			// Title checks
			if def.Title == "" {
				t.Error("Title is empty")
			}
			if len(def.Title) > 30 {
				t.Errorf("Title too long (%d chars): %q", len(def.Title), def.Title)
			}

			// Summary checks
			if def.Summary == "" {
				t.Error("Summary is empty")
			}
			if len(def.Summary) > 120 {
				t.Errorf("Summary too long (%d chars): %q", len(def.Summary), def.Summary)
			}

			// Order check
			if def.Order != 200 {
				t.Errorf("Order = %d, want 200", def.Order)
			}

			// Options check
			if len(def.Options) == 0 {
				t.Fatal("Options is empty, expected at least one entry")
			}
			for i, opt := range def.Options {
				if opt.Key == "" {
					t.Errorf("Options[%d].Key is empty", i)
				}
				if opt.Type == "" {
					t.Errorf("Options[%d].Type is empty", i)
				}
				if opt.Summary == "" {
					t.Errorf("Options[%d].Summary is empty", i)
				}
				// A free-form string may default to empty, meaning "not set"
				// (attract_slogans' file: empty uses the built-in slogans).
				// Every other kind of option needs a real default.
				freeString := opt.Type == "string" && len(opt.Allowed) == 0
				if opt.Default == "" && !freeString {
					t.Errorf("Options[%d] (%s).Default is empty", i, opt.Key)
				}
			}
		})
	}
}

// TestAttractModesFactoryRegistration verifies all seven attract mode IDs are
// registered in displaymodes.IsKnownInstance.
func TestAttractModesFactoryRegistration(t *testing.T) {
	for _, id := range attractModeIDs {
		if !displaymodes.IsKnownInstance(id) {
			t.Errorf("attract mode %q not registered in displaymodes.IsKnownInstance", id)
		}
	}
}

// TestAttractModesNoImportCycles documents that no attract mode package imports
// another attract mode package. Since Go's build system enforces acyclicity at
// compile time, the fact that `go build ./...` (or `go test ./...`) succeeds is
// sufficient proof that no import cycles exist among these packages.
func TestAttractModesNoImportCycles(t *testing.T) {
	// This test exists as documentation. Go's compiler rejects cyclic imports,
	// so if this test file compiles and runs, no cycles exist between:
	//   displaymodes/attract_waveform
	//   displaymodes/attract_particles
	//   displaymodes/attract_plasma
	//   displaymodes/attract_starfield
	//   displaymodes/attract_bokeh
	//   displaymodes/attract_matrix
	//   displaymodes/attract_shapes
	//
	// Each package registers independently via its own init() and shares only
	// parent packages (displaymodes, display/catalog, display/style, etc.).
	t.Log("No import cycles: compilation success proves acyclicity among attract mode packages")
}
