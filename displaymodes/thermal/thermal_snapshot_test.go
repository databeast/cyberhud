package thermal_test

import (
	"strings"
	"testing"
	"time"

	"github.com/databeast/cyberhud/displaymodes/thermal"
	"github.com/databeast/cyberhud/displaymodes/thermal/source"
	"github.com/databeast/cyberhud/internal/snapshot"
	"github.com/databeast/cyberhud/runtime/host"
)

// TestThermalSubstylePins guards the snapshot tests: pinning a style's
// sub-style on its own panel must select that style.
func TestThermalSubstylePins(t *testing.T) {
	snapshot.AssertSubstylePins(t, "thermal", thermal.ThermalRegistry)
}

// testThermalSnapshot returns a deterministic ThermalSnapshot for snapshot rendering.
func testThermalSnapshot() thermal.ThermalSnapshot {
	return thermal.ThermalSnapshot{
		Zones: []thermal.ZoneReading{
			{ZoneID: 0, Label: "cpu-thermal", TempC: 52.3, TripPoints: []thermal.TripPoint{{Type: "critical", TempC: 100.0}}},
			{ZoneID: 1, Label: "gpu-thermal", TempC: 47.8, TripPoints: []thermal.TripPoint{{Type: "critical", TempC: 95.0}}},
			{ZoneID: 2, Label: "pmic-thermal", TempC: 38.1, TripPoints: []thermal.TripPoint{{Type: "critical", TempC: 120.0}}},
		},
		Fans: []host.Fan{
			{Name: "pwm-fan", Source: host.FanCoolingDevice, RPM: 2310, HasRPM: true, Duty: 0.48, HasDuty: true, Zones: []int{0, 1}},
			{Name: "case fan1", Source: host.FanHwmon, RPM: 0, HasRPM: true, Zones: []int{2}},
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

// TestThermalStyleNamesHaveGalleryPrefix checks every style name is one the
// gallery pipeline classifies (category.Match).
func TestThermalStyleNamesHaveGalleryPrefix(t *testing.T) {
	for _, s := range thermal.ThermalRegistry.Enumerate() {
		if _, ok := matchCategory(s.ID().Name()); !ok {
			t.Errorf("style %q does not match any recognized category prefix", s.ID().Name())
		}
	}
}

// snapshotMode is thermal's snapshots: every style over three steady zones
// with a filled history, and the square median panel's overview as a GIF of
// the CPU heating through warning into critical and recovering.
func snapshotMode() snapshot.Mode {
	return snapshot.Mode{
		ID:     "thermal",
		Styles: snapshot.FromRegistry(thermal.ThermalRegistry),
		Reset: func() {
			thermal.SetPolicy(thermal.DefaultPolicy())
			thermal.ResetHistoryState()
			thermal.ResetSnapshotState()
		},
		Prepare: func(s snapshot.StyleInfo) func() {
			p := thermal.DefaultPolicy()
			p.Substyle = s.Substyle
			snap := testThermalSnapshot()
			return func() {
				thermal.SetPolicy(p)
				thermal.UpdateSnapshot(snap)
				for _, z := range snap.Zones {
					for i := 0; i < 64; i++ {
						thermal.RecordHistory(z.ZoneID, z.TempC+float64(i%5)*0.1)
					}
				}
			}
		},
		GIFs: []snapshot.GIFSpec{heatGIF("color-fast-240x240-overview"), heatGIF("color-fast-240x240-fans")},
	}
}

func TestSnapshotsPNG(t *testing.T) { snapshot.Run(t, snapshotMode()) }

func TestSnapshotsGIF(t *testing.T) { snapshot.RunGIFs(t, snapshotMode()) }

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

// heatGIF records the story on the named style. The test owns the data: it
// stops the live sampler and feeds one scripted reading every
// framesPerReading frames.
func heatGIF(name string) snapshot.GIFSpec {
	const framesPerReading = 15 // two readings a second at 33 ms frames
	p := thermal.DefaultPolicy()
	p.Substyle = thermal.ThermalRegistry.Lookup(name).ID().Substyle()
	return snapshot.GIFSpec{Style: name, Options: []snapshot.SnapshotOption{
		snapshot.WithFrameCount(framesPerReading * len(cpuHeat)),
		snapshot.WithPreRender(func() {
			source.Deactivate() // the scripted readings replace the host's
			thermal.SetPolicy(p)
			calm := storyThermal(0)
			for i := 0; i < 48; i++ { // a calm history before the story starts
				recordThermal(calm)
			}
		}),
		snapshot.WithBeforeFrame(func(frame int) {
			if frame > 0 && frame%framesPerReading == 0 {
				recordThermal(storyThermal(min(frame/framesPerReading, len(cpuHeat)-1)))
			}
		}),
	}}
}
