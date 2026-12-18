package schedule

import (
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/modes/schedule/source"
	"github.com/databeast/cyberhud/internal/snapshot"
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

// TestScheduleStylePins guards the snapshot tests: schedule has no
// sub-styles, so each style's own panel alone must select it.
func TestScheduleStylePins(t *testing.T) {
	snapshot.AssertSubstylePins(t, "schedule", scheduleRegistry)
}

// seedShowcase installs the showcase calendar and its policy together.
func seedShowcase() {
	snap, p := showcaseSnapshot()
	source.Seed(snap, p)
}

// framesPerReading paces the story GIF: two readings a second at 33 ms frames.
const framesPerReading = 15

// seedStory installs reading i of the story.
func seedStory(i int) {
	snap, p := storySnapshot(i)
	source.Seed(snap, p)
}

// snapshotMode is schedule's snapshots: every style over the showcase
// calendar, and the story on the square median panel as a GIF, one scripted
// reading every framesPerReading frames. The background fetcher is never
// activated; the test owns the calendar.
func snapshotMode() snapshot.Mode {
	return snapshot.Mode{
		ID:      "schedule",
		Styles:  snapshot.FromRegistry(scheduleRegistry),
		Reset:   source.Reset,
		Prepare: func(snapshot.StyleInfo) func() { return seedShowcase },
		GIFs: []snapshot.GIFSpec{{Style: "color-fast-240x240", Options: []snapshot.SnapshotOption{
			snapshot.WithFrameCount(framesPerReading * storyReadings),
			snapshot.WithPreRender(func() { seedStory(0) }),
			snapshot.WithBeforeFrame(func(frame int) {
				if frame > 0 && frame%framesPerReading == 0 {
					seedStory(min(frame/framesPerReading, storyReadings-1))
				}
			}),
		}}},
	}
}

func TestSnapshotsPNG(t *testing.T) { snapshot.Run(t, snapshotMode()) }

func TestSnapshotsGIF(t *testing.T) { snapshot.RunGIFs(t, snapshotMode()) }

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
