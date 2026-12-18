package dashboard

import (
	"testing"

	"github.com/databeast/cyberhud/display/modes/dashboard/source"
	"github.com/databeast/cyberhud/internal/snapshot"
	"github.com/databeast/cyberhud/runtime/host"
)

// TestDashboardStylePins guards the snapshot tests: dashboard has no
// sub-styles, so each style's own panel alone must select it.
func TestDashboardStylePins(t *testing.T) {
	snapshot.AssertSubstylePins(t, "dashboard", dashboardRegistry)
}

// mockContent shows the mock dashboard content.
func mockContent() { source.SetTestDashboardContent(source.MockDashboardContent()) }

// framesPerReading paces the story GIF: two readings a second at 33 ms frames.
const framesPerReading = 15

// snapshotMode is dashboard's snapshots: every style over the mock content,
// and two GIFs. The large-colour hero layout is the one layout that animates
// by itself (its uptime heartbeat dot pulses once a second); the square
// median panel tells the health story, one scripted verdict every
// framesPerReading frames.
func snapshotMode() snapshot.Mode {
	return snapshot.Mode{
		ID:     "dashboard",
		Styles: snapshot.FromRegistry(dashboardRegistry),
		Reset: func() {
			ResetPolicy()
			source.ResetTestDashboardContent()
		},
		Prepare: func(snapshot.StyleInfo) func() { return mockContent },
		GIFs: []snapshot.GIFSpec{
			{Style: "color-fast-800x480", Options: []snapshot.SnapshotOption{snapshot.WithPreRender(mockContent)}},
			{Style: "color-fast-240x240", Options: []snapshot.SnapshotOption{
				snapshot.WithFrameCount(framesPerReading * len(healthStory)),
				snapshot.WithPreRender(func() { source.SetTestDashboardContent(storyContent(0)) }),
				snapshot.WithBeforeFrame(func(frame int) {
					if frame > 0 && frame%framesPerReading == 0 {
						source.SetTestDashboardContent(storyContent(min(frame/framesPerReading, len(healthStory)-1)))
					}
				}),
			}},
		},
	}
}

func TestSnapshotsPNG(t *testing.T) { snapshot.Run(t, snapshotMode()) }

func TestSnapshotsGIF(t *testing.T) { snapshot.RunGIFs(t, snapshotMode()) }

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
