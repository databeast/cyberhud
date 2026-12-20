package gauges_test

import (
	"strings"
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/modes/gauges"
	"github.com/databeast/cyberhud/display/modes/gauges/source"
)

func TestSetReplacesAndEmptySetClears(t *testing.T) {
	t.Cleanup(gauges.ResetForTest)
	gauges.ResetForTest()

	if got := gauges.HandleForTest("set", `[{"label":"a","value":1},{"label":"b","value":2}]`); got != "OK gauges count=2" {
		t.Fatalf("set: %s", got)
	}
	if got := gauges.HandleForTest("set", `{"label":"c","value":3}`); got != "OK gauges count=1" {
		t.Fatalf("set: %s", got)
	}
	if n := len(gauges.GaugesForTest().Gauges); n != 1 {
		t.Fatalf("%d gauges after a second set, want 1", n)
	}
	if got := gauges.HandleForTest("set"); got != "OK gauges count=0" {
		t.Fatalf("empty set: %s", got)
	}
	if n := len(gauges.GaugesForTest().Gauges); n != 0 {
		t.Fatalf("%d gauges after an empty set, want 0", n)
	}
}

func TestUpdateKeepsTheOthers(t *testing.T) {
	t.Cleanup(gauges.ResetForTest)
	gauges.ResetForTest()

	gauges.HandleForTest("set", `[{"label":"a","value":1},{"label":"b","value":2}]`)
	if got := gauges.HandleForTest("update", `{"label":"b","value":20}`); got != "OK gauges count=2" {
		t.Fatalf("update: %s", got)
	}
	gs := gauges.GaugesForTest().Gauges
	if gs[0].Value != 1 || gs[1].Value != 20 {
		t.Fatalf("gauges after update: %+v", gs)
	}
	if got := gauges.HandleForTest("update"); !strings.HasPrefix(got, "ERR") {
		t.Fatalf("update with no payload: %s", got)
	}
}

// A refused push changes nothing.
func TestBadPayloadLeavesTheGaugesAlone(t *testing.T) {
	t.Cleanup(gauges.ResetForTest)
	gauges.ResetForTest()

	gauges.HandleForTest("set", `{"label":"a","value":1}`)
	for _, verb := range []string{"set", "update"} {
		got := gauges.HandleForTest(verb, `{"label":"a","value":"high"}`)
		if !strings.HasPrefix(got, "ERR") {
			t.Fatalf("%s accepted a bad payload: %s", verb, got)
		}
	}
	if gs := gauges.GaugesForTest().Gauges; len(gs) != 1 || gs[0].Value != 1 {
		t.Fatalf("gauges changed: %+v", gs)
	}
}

// get prints a payload that sets the same gauges again.
func TestGetRoundTrips(t *testing.T) {
	t.Cleanup(gauges.ResetForTest)
	gauges.ResetForTest()

	gauges.HandleForTest("set", `[{"label":"a","type":"ring","value":5,"min":-10,"max":10,"unit":"C","warn":8,"status":"hot"}]`)
	got := gauges.HandleForTest("get")
	payload, ok := strings.CutPrefix(got, "OK\n")
	if !ok {
		t.Fatalf("get: %s", got)
	}
	before := gauges.GaugesForTest().Gauges
	gauges.HandleForTest("set")
	if reply := gauges.HandleForTest("set", strings.Join(strings.Fields(payload), " ")); !strings.HasPrefix(reply, "OK") {
		t.Fatalf("the payload get printed was refused: %s\n%s", reply, payload)
	}
	after := gauges.GaugesForTest().Gauges
	if len(after) != 1 || after[0].Label != before[0].Label || after[0].Type != before[0].Type ||
		*after[0].Min != *before[0].Min || *after[0].Warn != *before[0].Warn || after[0].Status != before[0].Status {
		t.Fatalf("round trip changed the gauge:\n before %+v\n after  %+v", before[0], after[0])
	}
}

// The story the GIF plays reaches the states it is written to show.
func TestStoryPlaysOut(t *testing.T) {
	t.Cleanup(gauges.ResetForTest)
	gauges.ResetForTest()
	p := gauges.PolicySnapshot()
	p.StaleAfter = staleAfter * time.Second
	gauges.SetPolicy(p)

	byLabel := func() map[string]source.ResolvedGauge {
		m := map[string]source.ResolvedGauge{}
		for _, g := range gauges.ViewForTest().Gauges {
			m[g.Label] = g
		}
		return m
	}
	for i := range story {
		playStory(i)
		g := byLabel()
		switch i {
		case 0:
			if g["AIR"].Level != source.LevelNormal || g["HUMID"].Stale {
				t.Fatalf("reading 0 is not calm: %+v", g)
			}
		case 4:
			if g["AIR"].Level != source.LevelWarn {
				t.Fatalf("reading 4: air %v", g["AIR"].Level)
			}
		case 5:
			if g["AIR"].Level != source.LevelCrit || g["SOIL"].Level != source.LevelNormal {
				t.Fatalf("reading 5: air %v soil %v", g["AIR"].Level, g["SOIL"].Level)
			}
		case 6:
			if g["SOIL"].Level != source.LevelWarn {
				t.Fatalf("reading 6: soil %v", g["SOIL"].Level)
			}
		case 8:
			if g["SOIL"].Level != source.LevelCrit || g["HUMID"].Stale {
				t.Fatalf("reading 8: soil %v, humid stale %v (only 4s since its last push)", g["SOIL"].Level, g["HUMID"].Stale)
			}
		case 9:
			if !g["HUMID"].Stale {
				t.Fatalf("reading 9: humid should be stale, 6s after its last push")
			}
		case 11:
			if g["TANK"].Level != source.LevelWarn || g["AIR"].Level != source.LevelNormal {
				t.Fatalf("reading 11: tank %v air %v", g["TANK"].Level, g["AIR"].Level)
			}
		}
	}
}
