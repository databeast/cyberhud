package schedule

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/modes/schedule/source"
	"github.com/databeast/cyberhud/display/modes/testsnapshot"
)

// showcaseSnapshot builds a representative schedule state anchored to the render
// instant: one event in progress right now (so the card shows its live accent
// title and time window) plus two upcoming entries (so ShowUpcoming has a "next:"
// line to preview). Anchoring to now at seed time is safe because the render path
// reads time.Now() microseconds later, within the active window.
//
// Without this the gallery rendered every panel as "No calendar set", which
// showcases none of the mode's actual layout.
func showcaseSnapshot() (source.Snapshot, source.Policy) {
	now := time.Now()
	events := []source.Event{
		{
			Summary:  "Standup",
			Location: "Room 2",
			Start:    now.Add(-15 * time.Minute),
			End:      now.Add(45 * time.Minute),
		},
		{
			Summary: "Design review",
			Start:   now.Add(90 * time.Minute),
			End:     now.Add(150 * time.Minute),
		},
		{
			Summary: "1:1 with Sam",
			Start:   now.Add(4 * time.Hour),
			End:     now.Add(4*time.Hour + 30*time.Minute),
		},
	}
	snap := source.Snapshot{
		Sequence:     1,
		Loaded:       true,
		Source:       "showcase.ics",
		FetchedAt:    now,
		Events:       events,
		CalendarName: "Work",
	}
	p := source.DefaultPolicy()
	p.Source = "showcase.ics"
	p.ShowUpcoming = true
	return snap, p
}

// snapshotOutputDir is the persistent directory where schedule snapshot PNGs are written.
var snapshotOutputDir = filepath.Join("snapshots")

// TestScheduleStylePins guards the snapshot tests: schedule has no
// sub-styles, so each style's own panel alone must select it.
func TestScheduleStylePins(t *testing.T) {
	testsnapshot.AssertSubstylePins(t, "schedule", scheduleRegistry)
}


// TestSchedulePNGSnapshots enumerates every registered schedule style and
// renders a snapshot PNG for each through the full production render pipeline.
// The background calendar fetcher is never activated here, so each style renders
// its deterministic empty-calendar ("nothing scheduled") card.
func TestSchedulePNGSnapshots(t *testing.T) {
	styles := scheduleRegistry.Enumerate()
	if len(styles) == 0 {
		t.Fatal("scheduleRegistry contains zero styles")
	}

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
			if reqs.MinWidth == 0 || reqs.MinHeight == 0 {
				t.Skip("skipping: style has unconstrained dimensions")
			}

			category := testsnapshot.CategoryFor(reqs.Capability)

			pngPath := testsnapshot.RenderSnapshot(t,
				testsnapshot.WithMode("schedule"),
				testsnapshot.WithDimensions(reqs.MinWidth, reqs.MinHeight),
				testsnapshot.WithDisplayCategory(category),
				testsnapshot.WithOutputDir(snapshotOutputDir),
				testsnapshot.WithBasename(s.Name()),
				testsnapshot.WithReset(func() {
					source.ResetForTest()
				}),
				testsnapshot.WithPreRender(func() {
					// Seed a representative calendar, then point the policy at the
					// style under test. SetSnapshotForTest installs both snapshot
					// and policy atomically; set the target style on that policy.
					snap, p := showcaseSnapshot()
					source.SetSnapshotForTest(snap, p)
				}),
			)

			testsnapshot.VerifyAll(t, pngPath, reqs.MinWidth, reqs.MinHeight)
		})
	}
}

// Story time-lapse: every reading moves the calendar storyStep earlier
// against the wall clock the render reads, so the GIF watches an hour pass.
const (
	storyStep     = 5 * time.Minute
	storyReadings = 12
)

// storySnapshot is reading i of the story: the stand-up running out, the
// card counting down to the design review, then the review starting.
func storySnapshot(i int) (source.Snapshot, source.Policy) {
	at := time.Now().Add(-time.Duration(i) * storyStep)
	events := []source.Event{
		{Summary: "Standup", Location: "Room 2", Start: at.Add(-50 * time.Minute), End: at.Add(10 * time.Minute)},
		{Summary: "Design review", Location: "Lab", Start: at.Add(35 * time.Minute), End: at.Add(95 * time.Minute)},
		{Summary: "1:1 with Sam", Start: at.Add(4 * time.Hour), End: at.Add(4*time.Hour + 30*time.Minute)},
	}
	snap := source.Snapshot{
		Sequence:     uint64(i + 1),
		Loaded:       true,
		Source:       "showcase.ics",
		FetchedAt:    time.Now(),
		Events:       events,
		CalendarName: "Work",
	}
	p := source.DefaultPolicy()
	p.Source = "showcase.ics"
	p.ShowUpcoming = true
	return snap, p
}

// TestScheduleGIFSnapshots records the story on the square median panel, one
// scripted reading every framesPerReading frames. The background fetcher is
// never activated; the test owns the calendar. Runs after the PNG test,
// which clears the snapshot directory.
func TestScheduleGIFSnapshots(t *testing.T) {
	const framesPerReading = 15 // two readings a second at 33 ms frames
	const name = "color-fast-240x240"
	seed := func(i int) {
		snap, p := storySnapshot(i)
		source.SetSnapshotForTest(snap, p)
	}
	t.Cleanup(source.ResetForTest)
	testsnapshot.RenderGIFSet(t, "schedule", snapshotOutputDir,
		testsnapshot.SelectGIFStyles(scheduleRegistry.Enumerate(), name),
		testsnapshot.WithFrameCount(framesPerReading*storyReadings),
		testsnapshot.WithReset(source.ResetForTest),
		testsnapshot.WithPreRender(func() { seed(0) }),
		testsnapshot.WithBeforeFrame(func(frame int) {
			if frame > 0 && frame%framesPerReading == 0 {
				seed(min(frame/framesPerReading, storyReadings-1))
			}
		}),
	)
}
