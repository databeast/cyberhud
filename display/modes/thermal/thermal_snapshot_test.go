package thermal_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/modes/testsnapshot"
	"github.com/databeast/cyberhud/display/modes/thermal"
	"github.com/databeast/cyberhud/display/modes/thermal/source"
	"github.com/databeast/cyberhud/display/modes/thermal/tests"
	"github.com/databeast/cyberhud/display/style"
)

// TestThermalSubstylePins guards the snapshot tests: pinning a style's
// sub-style on its own panel must select that style.
func TestThermalSubstylePins(t *testing.T) {
	testsnapshot.AssertSubstylePins(t, "thermal", thermal.ThermalRegistry)
}

// snapshotOutputDir is the persistent directory where thermal snapshot PNGs are written.
var snapshotOutputDir = filepath.Join("snapshots")

// testThermalSnapshot returns a deterministic ThermalSnapshot for snapshot rendering.
func testThermalSnapshot() thermal.ThermalSnapshot {
	return thermal.ThermalSnapshot{
		Zones: []thermal.ZoneReading{
			{ZoneID: 0, Label: "cpu-thermal", TempC: 52.3, TripPoints: []thermal.TripPoint{{Type: "critical", TempC: 100.0}}},
			{ZoneID: 1, Label: "gpu-thermal", TempC: 47.8, TripPoints: []thermal.TripPoint{{Type: "critical", TempC: 95.0}}},
			{ZoneID: 2, Label: "pmic-thermal", TempC: 38.1, TripPoints: []thermal.TripPoint{{Type: "critical", TempC: 120.0}}},
		},
		Timestamp: time.Date(2024, 1, 15, 14, 30, 5, 0, time.UTC),
	}
}

// displayCategory represents a display category name, mirroring the gallery
// pipeline's category.Category type for prefix classification.
type displayCategory string

const (
	catColor     displayCategory = "Color"
	catGrayscale displayCategory = "Grayscale"
	catMono      displayCategory = "Mono"
)

// prefixMapping associates a filename prefix with a display category.
type prefixMapping struct {
	prefix   string
	category displayCategory
}

// recognizedPrefixes mirrors category.Prefixes — ordered longest-first for
// correct longest-prefix matching. This must stay in sync with
// buildtools/docsnap/internal/category.Prefixes.
var recognizedPrefixes = []prefixMapping{
	{prefix: "color-slow-", category: catColor},
	{prefix: "color-fast-", category: catColor},
	{prefix: "grayscale-fast-", category: catGrayscale},
	{prefix: "grayscale-slow-", category: catGrayscale},
	{prefix: "mono-slow-", category: catMono},
	{prefix: "mono-fast-", category: catMono},
	{prefix: "color-", category: catColor},
	{prefix: "mono-", category: catMono},
}

// matchCategory returns the display category for a style name using
// longest-prefix matching, mirroring category.Match from the gallery pipeline.
func matchCategory(name string) (displayCategory, bool) {
	var bestCat displayCategory
	bestLen := 0
	for _, pm := range recognizedPrefixes {
		if strings.HasPrefix(name, pm.prefix) && len(pm.prefix) > bestLen {
			bestCat = pm.category
			bestLen = len(pm.prefix)
		}
	}
	if bestLen == 0 {
		return "", false
	}
	return bestCat, true
}

// TestThermalPNGSnapshots enumerates all registered thermal styles and generates
// a snapshot PNG for each via the full production render pipeline using the
// snapshottest framework.
func TestThermalPNGSnapshots(t *testing.T) {
	styles := tests.ThermalRegistry.Enumerate()
	if len(styles) == 0 {
		t.Fatal("thermalRegistry contains zero styles")
	}

	// Pre-flight check: verify every style name is recognized by matchCategory
	// (mirrors category.Match from the gallery pipeline).
	var prefixList []string
	for _, pm := range recognizedPrefixes {
		prefixList = append(prefixList, pm.prefix)
	}
	knownPrefixes := strings.Join(prefixList, ", ")
	for _, s := range styles {
		if _, ok := matchCategory(s.Name()); !ok {
			t.Fatalf("style %q does not match any recognized category prefix; recognized prefixes: [%s]",
				s.Name(), knownPrefixes)
		}
	}

	// Ensure the output directory exists and is clean.
	if err := os.RemoveAll(snapshotOutputDir); err != nil {
		t.Fatalf("failed to clean snapshot output directory: %v", err)
	}
	if err := os.MkdirAll(snapshotOutputDir, 0o755); err != nil {
		t.Fatalf("failed to create snapshot output directory: %v", err)
	}

	for _, s := range styles {
		s := s
		t.Run(s.Name(), func(t *testing.T) {
			reqs := s.Requirements()

			// Use preferred dimensions for a representative screenshot; fall back
			// to minimum if preferred is unset.
			width, height := reqs.PreferredWidth, reqs.PreferredHeight
			if width == 0 {
				width = reqs.MinWidth
			}
			if height == 0 {
				height = reqs.MinHeight
			}
			if width == 0 || height == 0 {
				t.Skip("skipping: style has unconstrained dimensions")
			}

			// The gallery pipeline must recognize the name (category.Match);
			// the panel simulated is the one the style's capability names.
			if _, ok := matchCategory(s.Name()); !ok {
				t.Fatalf("style %q: matchCategory returned no match", s.Name())
			}
			displayCat := testsnapshot.CategoryForName(s.Name())

			// Build a policy that targets the current style.
			p := thermal.DefaultPolicy()
			p.Substyle = style.SubstyleOf(s.Name())

			// Seed deterministic snapshot and history data.
			snap := testThermalSnapshot()

			// Render through the snapshottest framework.
			pngPath := testsnapshot.RenderSnapshot(t,
				testsnapshot.WithMode("thermal"),
				testsnapshot.WithDimensions(width, height),
				testsnapshot.WithDisplayCategory(displayCat),
				testsnapshot.WithOutputDir(snapshotOutputDir),
				testsnapshot.WithBasename(s.Name()),
				testsnapshot.WithReset(func() {
					_ = thermal.SetPolicy(thermal.DefaultPolicy())
					tests.ResetHistoryState()
					tests.ResetSnapshotState()
				}),
				testsnapshot.WithPreRender(func() {
					_ = thermal.SetPolicy(p)
					thermal.UpdateSnapshot(snap)
					for _, z := range snap.Zones {
						for i := 0; i < 64; i++ {
							thermal.RecordHistory(z.ZoneID, z.TempC+float64(i%5)*0.1)
						}
					}
				}),
			)

			// Verify output using the framework's verification helpers.
			testsnapshot.VerifyAll(t, pngPath, width, height)
		})
	}
}

// cpuHeat is the story the GIF tells, as the CPU zone's temperature at each
// reading: a sustained load heats it past the warning threshold (70) and the
// critical one (90), the SoC throttles, and it cools back down. The GPU
// follows a few degrees behind; the PMIC barely moves.
var cpuHeat = []float64{52, 58, 66, 73, 80, 86, 91, 94, 88, 78, 66, 57}

// storyThermal is reading i of the story.
func storyThermal(i int) thermal.ThermalSnapshot {
	snap := testThermalSnapshot()
	snap.Zones[0].TempC = cpuHeat[i]
	snap.Zones[1].TempC = cpuHeat[i] - 5
	snap.Zones[2].TempC = 38 + cpuHeat[i]/20
	snap.Timestamp = snap.Timestamp.Add(time.Duration(i) * time.Second)
	return snap
}

func recordThermal(snap thermal.ThermalSnapshot) {
	thermal.UpdateSnapshot(snap)
	for _, z := range snap.Zones {
		thermal.RecordHistory(z.ZoneID, z.TempC)
	}
}

// TestThermalGIFSnapshots records the story on the square median panel's
// main view: the CPU heating through warning into critical and recovering.
// The test owns the data: it stops the live sampler and feeds one scripted
// reading every framesPerReading frames. Runs after the PNG test, which
// clears the snapshot directory.
func TestThermalGIFSnapshots(t *testing.T) {
	const framesPerReading = 15 // two readings a second at 33 ms frames
	const name = "color-fast-240x240-overview"
	p := thermal.DefaultPolicy()
	p.Substyle = style.SubstyleOf(name)
	reset := func() {
		_ = thermal.SetPolicy(thermal.DefaultPolicy())
		tests.ResetHistoryState()
		tests.ResetSnapshotState()
	}
	t.Cleanup(reset)
	testsnapshot.RenderGIFSet(t, "thermal", snapshotOutputDir,
		testsnapshot.SelectGIFStyles(tests.ThermalRegistry.Enumerate(), name),
		testsnapshot.WithFrameCount(framesPerReading*len(cpuHeat)),
		testsnapshot.WithReset(reset),
		testsnapshot.WithPreRender(func() {
			source.Deactivate() // the scripted readings replace the host's
			_ = thermal.SetPolicy(p)
			calm := storyThermal(0)
			for i := 0; i < 48; i++ { // a calm history before the story starts
				recordThermal(calm)
			}
		}),
		testsnapshot.WithBeforeFrame(func(frame int) {
			if frame > 0 && frame%framesPerReading == 0 {
				recordThermal(storyThermal(min(frame/framesPerReading, len(cpuHeat)-1)))
			}
		}),
	)
}
