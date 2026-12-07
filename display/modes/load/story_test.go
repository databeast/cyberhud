package load_test

import (
	"testing"

	"github.com/databeast/cyberhud/display/modes/load"
	"github.com/databeast/cyberhud/display/modes/load/source"
)

// TestStoryPlaysOut checks that NewStorySampler, the script behind the GIF
// snapshots, really tells the story they are meant to show: calm, a runaway
// taking the centre and the machine raising the alarm, then a full recovery.
func TestStoryPlaysOut(t *testing.T) {
	load.SetSamplerForTest(load.NewStorySampler()) // reading 0
	at := make([]source.Snapshot, load.StoryReadings)
	at[0] = source.Latest()
	for r := 1; r < load.StoryReadings; r++ {
		load.AdvanceForTest(1)
		at[r] = source.Latest()
	}

	if s := at[11]; !s.OK || len(s.Items) != 0 || s.Machine.Alarm {
		t.Errorf("reading 11 should be calm: %d items, alarm %v", len(s.Items), s.Machine.Alarm)
	}

	s := at[45]
	if len(s.Items) == 0 || s.Items[0].Name != "python3" {
		t.Fatalf("reading 45: hero should be python3, got %+v", s.Items)
	}
	if s.Items[0].Severity < 0.9 {
		t.Errorf("reading 45: runaway severity %v, want near 1", s.Items[0].Severity)
	}
	if !s.Machine.Alarm {
		t.Errorf("reading 45: machine severity %v, want alarm", s.Machine.Severity)
	}
	names := map[string]bool{}
	for _, it := range s.Items {
		names[it.Name] = true
	}
	for _, want := range []string{"chromium", "rsync"} {
		if !names[want] {
			t.Errorf("reading 45: %s should be listed, got %v", want, names)
		}
	}
	for _, quiet := range []string{"sshd", "nginx", "postgres"} {
		if names[quiet] {
			t.Errorf("reading 45: %s is below the threshold and must not be listed", quiet)
		}
	}

	lingered := false
	for r := 50; r < load.StoryReadings; r++ {
		for _, it := range at[r].Items {
			if it.Name == "python3" && it.Lingering {
				lingered = true
			}
		}
	}
	if !lingered {
		t.Error("python3 should linger (dimmed) after it exits")
	}

	if s := at[load.StoryReadings-1]; len(s.Items) != 0 || s.Machine.Alarm {
		t.Errorf("final reading should be calm again: %d items %+v, alarm %v", len(s.Items), s.Items, s.Machine.Alarm)
	}
}
