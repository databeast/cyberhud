package dashboard

import (
	"image"
	"image/color"
	"os"
	"path/filepath"
	"testing"

	"github.com/databeast/cyberhud/display/modes/dashboard/source"
	"github.com/databeast/cyberhud/display/modes/testsnapshot"
	"github.com/databeast/cyberhud/runtime/host"
)

// TestDashboardStylePins guards the snapshot tests: dashboard has no
// sub-styles, so each style's own panel alone must select it.
func TestDashboardStylePins(t *testing.T) {
	testsnapshot.AssertSubstylePins(t, "dashboard", dashboardRegistry)
}

// snapshotOutputDir is the persistent directory where snapshot PNGs are written.
// Located at snapshots/ relative to this test file, so the output
// survives the test run and can be visually inspected or committed as golden files.
var snapshotOutputDir = filepath.Join("snapshots")

// TestDashboardPNGSnapshots enumerates all registered dashboard styles and runs a subtest
// for each. It guards against registry drift by asserting exactly 176 styles.
// Output PNGs are written to snapshots/ for visual inspection.
//
// Uses the snapshottest framework to render through the full production pipeline
// (PNGPanel → Region → ModeEngine → RegionRenderer.Render).
//

func TestDashboardPNGSnapshots(t *testing.T) {
	styles := dashboardRegistry.Enumerate()

	// Ensure the output directory exists and is clean.
	if err := os.RemoveAll(snapshotOutputDir); err != nil {
		t.Fatalf("failed to clean snapshot output directory: %v", err)
	}
	if err := os.MkdirAll(snapshotOutputDir, 0o755); err != nil {
		t.Fatalf("failed to create snapshot output directory: %v", err)
	}

	for _, s := range styles {
		s := s // capture range variable
		t.Run(s.Name(), func(t *testing.T) {
			// Read style requirements and skip if dimensions are unconstrained.
			reqs := s.Requirements()
			if reqs.MinWidth == 0 || reqs.MinHeight == 0 {
				t.Skip("skipping: style has unconstrained dimensions (MinWidth or MinHeight is 0)")
			}

			// Derive display category from the style name.
			category := testsnapshot.CategoryForName(s.Name())

			// Render through the snapshottest framework.
			pngPath := testsnapshot.RenderSnapshot(t,
				testsnapshot.WithMode("dashboard"),
				testsnapshot.WithDimensions(reqs.MinWidth, reqs.MinHeight),
				testsnapshot.WithDisplayCategory(category),
				testsnapshot.WithOutputDir(snapshotOutputDir),
				testsnapshot.WithBasename(s.Name()),
				testsnapshot.WithIconGetter(stubIconGetter),
				testsnapshot.WithReset(func() {
					ResetPolicy()
					source.ResetTestDashboardContent()
				}),
				testsnapshot.WithPreRender(func() {
					source.SetTestDashboardContent(source.MockDashboardContent())
				}),
			)

			// Verify output using the framework's verification helpers.
			testsnapshot.VerifyAll(t, pngPath, reqs.MinWidth, reqs.MinHeight)
		})
	}
}

// stubIconGetter provides a minimal icon getter for dashboard sprite rendering.
// It returns a small 8x8 colored image for any requested icon name.
func stubIconGetter(name string) (image.Image, bool) {
	img := image.NewRGBA(image.Rect(0, 0, 8, 8))
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			img.Set(x, y, color.RGBA{R: 0, G: 200, B: 0, A: 255})
		}
	}
	return img, true
}


// TestDashboardGIFSnapshots records the large-colour hero layout, the one
// dashboard layout that animates: its uptime heartbeat dot pulses once a
// second. Every other layout is static between data samples.
func TestDashboardGIFSnapshots(t *testing.T) {
	const hero = "color-fast-800x480"
	testsnapshot.RenderGIFSet(t, "dashboard", snapshotOutputDir,
		testsnapshot.SelectGIFStyles(dashboardRegistry.Enumerate(), hero),
		testsnapshot.WithReset(func() {
			ResetPolicy()
			source.ResetTestDashboardContent()
		}),
		testsnapshot.WithPreRender(func() {
			source.SetTestDashboardContent(source.MockDashboardContent())
		}),
	)
}

// healthStory is the story the square panel's GIF tells, one health verdict
// per reading: a healthy box heats up under load, runs short of memory and
// goes critical, then the load ends and it recovers.
var healthStory = []host.Health{
	{},
	{},
	{Overall: host.SeverityWarn, Degraded: []host.Contributor{{Name: "TEMP", Detail: "72C", Severity: host.SeverityWarn}}},
	{Overall: host.SeverityWarn, Degraded: []host.Contributor{{Name: "TEMP", Detail: "79C", Severity: host.SeverityWarn}}},
	{Overall: host.SeverityWarn, Degraded: []host.Contributor{
		{Name: "TEMP", Detail: "83C", Severity: host.SeverityWarn},
		{Name: "MEM", Detail: "88%", Severity: host.SeverityWarn}}},
	{Overall: host.SeverityCritical, Degraded: []host.Contributor{
		{Name: "TEMP", Detail: "87C", Severity: host.SeverityCritical},
		{Name: "MEM", Detail: "94%", Severity: host.SeverityCritical}}},
	{Overall: host.SeverityCritical, Degraded: []host.Contributor{
		{Name: "TEMP", Detail: "88C", Severity: host.SeverityCritical},
		{Name: "MEM", Detail: "96%", Severity: host.SeverityCritical}}},
	{Overall: host.SeverityWarn, Degraded: []host.Contributor{{Name: "TEMP", Detail: "80C", Severity: host.SeverityWarn}}},
	{Overall: host.SeverityWarn, Degraded: []host.Contributor{{Name: "TEMP", Detail: "73C", Severity: host.SeverityWarn}}},
	{},
	{},
}

// storyContent is reading i of the health story.
func storyContent(i int) source.DashboardContent {
	c := source.MockDashboardContent()
	c.Health = healthStory[i]
	return c
}

// TestDashboardStoryGIFSnapshots records the health story on the square
// median panel, one scripted verdict every framesPerReading frames.
func TestDashboardStoryGIFSnapshots(t *testing.T) {
	const framesPerReading = 15 // two readings a second at 33 ms frames
	const name = "color-fast-240x240"
	reset := func() {
		ResetPolicy()
		source.ResetTestDashboardContent()
	}
	t.Cleanup(reset)
	testsnapshot.RenderGIFSet(t, "dashboard", snapshotOutputDir,
		testsnapshot.SelectGIFStyles(dashboardRegistry.Enumerate(), name),
		testsnapshot.WithFrameCount(framesPerReading*len(healthStory)),
		testsnapshot.WithIconGetter(stubIconGetter),
		testsnapshot.WithReset(reset),
		testsnapshot.WithPreRender(func() {
			source.SetTestDashboardContent(storyContent(0))
		}),
		testsnapshot.WithBeforeFrame(func(frame int) {
			if frame > 0 && frame%framesPerReading == 0 {
				source.SetTestDashboardContent(storyContent(min(frame/framesPerReading, len(healthStory)-1)))
			}
		}),
	)
}
