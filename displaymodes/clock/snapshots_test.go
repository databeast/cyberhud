package clock

import (
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/border"
	"github.com/databeast/cyberhud/displaymodes/clock/source"
	"github.com/databeast/cyberhud/internal/snapshot"
	"github.com/databeast/cyberhud/runtime/host"
	"pgregory.net/rapid"
)

// referenceTime is the fixed time value used for deterministic snapshot rendering.
var referenceTime = time.Date(2024, 1, 15, 14, 30, 5, 0, time.UTC)

// testPolicy returns the fixed clock policy used across all snapshot tests.
func testPolicy() source.Policy {
	return source.Policy{
		Substyle:    "",
		ShowSeconds: true,
		TimeFormat:  "24h",
		DateFormat:  "YYYY-MM-DD",
		Timezone:    "UTC",
		ShowWeekday: true,
		BlinkColon:  false,
		FGColor:     "cyan",
		ShowLED:     true,
		SecondsBar:  "none",
		ShowDaybar:  false,
	}
}

// setTestBorder gives the snapshots the framed look they always had: the
// clock's border on, in emerald. resetTestBorder returns it to auto.
func setTestBorder() {
	border.Decoration.Set("clock", string(border.KeyEnabled), "true")
	border.Decoration.Set("clock", string(border.KeyColor), "emerald")
}

func resetTestBorder() {
	border.Decoration.Clear("clock")
}

// gifStart is where the GIF's scripted wall clock starts: a few seconds before
// midnight, so the face rolls over the date and the weekday as it plays.
var gifStart = time.Date(2024, 1, 15, 23, 59, 55, 0, time.UTC)

// gifDuration is how long each clock GIF runs.
const gifDuration = 6 * time.Second

// clockGIF records the face of the named style running through midnight on a
// scripted wall clock that moves with the frames.
func clockGIF(name string) snapshot.GIFSpec {
	interval := snapshot.DefaultGIFInterval
	p := testPolicy()
	p.Substyle = clockRegistry.Lookup(name).ID().Substyle()
	p.FGColor = DefaultPolicy().FGColor
	return snapshot.GIFSpec{Style: name, Options: []snapshot.SnapshotOption{
		snapshot.WithFrameCount(int(gifDuration / interval)),
		snapshot.WithPreRender(func() {
			SetPolicy(p)
			setTestBorder()
			wallClock = func() time.Time { return gifStart }
		}),
		snapshot.WithBeforeFrame(func(frame int) {
			at := gifStart.Add(time.Duration(frame) * interval)
			wallClock = func() time.Time { return at }
		}),
	}}
}

// snapshotMode is the clock's snapshots: every style in the fixed test
// policy with the border on, and the square median panel's face, plain,
// odometer and nixie, as GIFs.
func snapshotMode() snapshot.Mode {
	return snapshot.Mode{
		ID:     "clock",
		Styles: snapshot.FromRegistry(clockRegistry),
		Reset: func() {
			SetPolicy(DefaultPolicy())
			resetTestBorder()
			wallClock = host.Now
		},
		Prepare: func(s snapshot.StyleInfo) func() {
			p := testPolicy()
			p.Substyle = s.Substyle
			return func() {
				SetPolicy(p)
				setTestBorder()
			}
		},
		GIFs: []snapshot.GIFSpec{clockGIF("color-fast-240x240"), clockGIF("color-fast-240x240-odometer"), clockGIF("color-fast-240x240-nixie")},
	}
}

func TestSnapshotsPNG(t *testing.T) { snapshot.Run(t, snapshotMode()) }

func TestSnapshotsGIF(t *testing.T) { snapshot.RunGIFs(t, snapshotMode()) }

// Property 2: Full pipeline render produces a valid PNG with correct dimensions
//
// For any style in the clock registry with MinWidth > 0 and MinHeight > 0,
// rendering through the snapshot harness SHALL produce a decodable PNG file
// whose image dimensions equal the style's MinWidth and MinHeight.
//

func TestProperty_FullPipelineRenderProducesValidPNG(t *testing.T) {
	allStyles := snapshot.FromRegistry(clockRegistry)
	if len(allStyles) == 0 {
		t.Fatal("clockRegistry contains zero sized styles")
	}

	rapid.Check(t, func(rt *rapid.T) {
		s := allStyles[rapid.IntRange(0, len(allStyles)-1).Draw(rt, "styleIndex")]
		snapshot.VerifyAll(t, renderScratch(t, s), s.Width, s.Height)
	})
}

// renderScratch renders s in the test policy into a scratch directory.
func renderScratch(t *testing.T, s snapshot.StyleInfo) string {
	p := testPolicy()
	p.Substyle = s.Substyle
	return snapshot.RenderSnapshot(t,
		snapshot.WithMode("clock"),
		snapshot.WithDimensions(s.Width, s.Height),
		snapshot.WithDisplayCategory(s.Category()),
		snapshot.WithOutputDir(t.TempDir()),
		snapshot.WithBasename(s.Name),
		snapshot.WithReset(func() { SetPolicy(DefaultPolicy()) }),
		snapshot.WithPreRender(func() { SetPolicy(p) }),
	)
}

// Property 1: PNGPanel configuration is correctly derived from SurfaceRequirements
//
// For any style in the clock registry with MinWidth > 0 and MinHeight > 0,
// the derived PNGPanel configuration SHALL have dimensions equal to the style's
// MinWidth and MinHeight, and a color mode of FullColor when NeedsColor is true
// or Monochrome when NeedsColor is false.
//

func TestProperty_PNGPanelConfigDerivedFromRequirements(t *testing.T) {
	allStyles := snapshot.FromRegistry(clockRegistry)
	if len(allStyles) == 0 {
		t.Fatal("clockRegistry contains zero sized styles")
	}

	rapid.Check(t, func(rt *rapid.T) {
		s := allStyles[rapid.IntRange(0, len(allStyles)-1).Draw(rt, "styleIndex")]
		snapshot.VerifyDimensions(t, renderScratch(t, s), s.Width, s.Height)
	})
}

// TestSnapshotHelperValues verifies that BuildSnapshot produces the expected
// deterministic field values when given the test policy and reference time.

func TestSnapshotHelperValues(t *testing.T) {
	// Set the policy so BuildSnapshot produces deterministic output.
	SetPolicy(testPolicy())
	defer SetPolicy(DefaultPolicy())

	snap := BuildSnapshot(referenceTime)

	if snap.Time != "14:30:05" {
		t.Errorf("BuildSnapshot().Time = %q, want %q", snap.Time, "14:30:05")
	}
	if snap.Date != "2024-01-15" {
		t.Errorf("BuildSnapshot().Date = %q, want %q", snap.Date, "2024-01-15")
	}
	if snap.Weekday != "Monday" {
		t.Errorf("BuildSnapshot().Weekday = %q, want %q", snap.Weekday, "Monday")
	}
}

// TestPolicyHelperValues verifies that testPolicy() returns field values matching
// the specification for deterministic rendering.
func TestPolicyHelperValues(t *testing.T) {
	p := testPolicy()

	expectedStyle := ""
	if p.Substyle != expectedStyle {
		t.Errorf("testPolicy().Substyle = %q, want %q", p.Substyle, expectedStyle)
	}
	if p.ShowSeconds != true {
		t.Errorf("testPolicy().ShowSeconds = %v, want true", p.ShowSeconds)
	}
	if p.TimeFormat != "24h" {
		t.Errorf("testPolicy().TimeFormat = %q, want %q", p.TimeFormat, "24h")
	}
	if p.DateFormat != "YYYY-MM-DD" {
		t.Errorf("testPolicy().DateFormat = %q, want %q", p.DateFormat, "YYYY-MM-DD")
	}
	if p.Timezone != "UTC" {
		t.Errorf("testPolicy().Timezone = %q, want %q", p.Timezone, "UTC")
	}
	if p.ShowWeekday != true {
		t.Errorf("testPolicy().ShowWeekday = %v, want true", p.ShowWeekday)
	}
	if p.BlinkColon != false {
		t.Errorf("testPolicy().BlinkColon = %v, want false", p.BlinkColon)
	}

	if p.FGColor != "cyan" {
		t.Errorf("testPolicy().FGColor = %q, want %q", p.FGColor, "cyan")
	}
	if p.ShowLED != true {
		t.Errorf("testPolicy().ShowLED = %v, want true", p.ShowLED)
	}
	if p.SecondsBar != "none" {
		t.Errorf("testPolicy().SecondsBar = %q, want %q", p.SecondsBar, "none")
	}
	if p.ShowDaybar != false {
		t.Errorf("testPolicy().ShowDaybar = %v, want false", p.ShowDaybar)
	}
}

// TestSubstylePinsSelectEachStyle guards the snapshot tests above: pinning a
// style's sub-style on its own panel must draw that style.
func TestSubstylePinsSelectEachStyle(t *testing.T) {
	snapshot.AssertSubstylePins(t, "clock", clockRegistry)
}

// TestStyleCountGuard verifies that the clock registry contains exactly 300 styles,
// ensuring the test suite's count guard assertion remains valid.

func TestStyleCountGuard(t *testing.T) {
	styles := clockRegistry.Enumerate()
	if len(styles) != 300 {
		t.Fatalf("clockRegistry.Enumerate() returned %d styles, want 300", len(styles))
	}
}
