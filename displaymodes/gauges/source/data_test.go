package source

import (
	"strings"
	"testing"
)

func TestParsePayloadShapes(t *testing.T) {
	cases := []struct {
		name, payload string
		labels        []string
	}{
		{"number", "50", []string{"gauge-1"}},
		{"object", `{"label":"disk","value":12,"max":24}`, []string{"disk"}},
		{"array", `[{"label":"cpu","value":42},{"label":"mem","value":88}]`, []string{"cpu", "mem"}},
		{"array of numbers", `[10, 20, 30]`, []string{"gauge-1", "gauge-2", "gauge-3"}},
		{"wrapped", `{"gauges":[{"label":"a","value":1}]}`, []string{"a"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			gs, err := ParsePayload(c.payload)
			if err != nil {
				t.Fatalf("ParsePayload: %v", err)
			}
			if len(gs) != len(c.labels) {
				t.Fatalf("got %d gauges, want %d", len(gs), len(c.labels))
			}
			for i, want := range c.labels {
				if gs[i].Label != want {
					t.Errorf("gauge %d label %q, want %q", i, gs[i].Label, want)
				}
			}
		})
	}
}

// A script's mistakes are errors that name the gauge and the problem, never a
// silently wrong gauge.
func TestParsePayloadRejects(t *testing.T) {
	cases := []struct{ name, payload, want string }{
		{"empty", "  ", "empty"},
		{"not json", "hello", "number or an object"},
		{"missing value", `{"label":"a"}`, "missing value"},
		{"text value", `{"label":"a","value":"high"}`, "gauge 1"},
		{"unknown field", `{"label":"a","value":1,"warm":5}`, "unknown field"},
		{"unknown type", `{"label":"a","value":1,"type":"dial"}`, `type "dial"`},
		{"unknown accent", `{"label":"a","value":1,"accent":"mauve"}`, "unknown color"},
		{"empty range", `{"label":"a","value":1,"min":5,"max":5}`, "max must be above min"},
		{"duplicate label", `[{"label":"a","value":1},{"label":"a","value":2}]`, "already gauge 1"},
		{"no gauges", `[]`, "no gauges"},
		{"wrapped with extras", `{"gauges":[{"value":1}],"x":1}`, "nothing else"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := ParsePayload(c.payload)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("error %v, want one containing %q", err, c.want)
			}
		})
	}
}

func TestParsePayloadCapsGaugeCount(t *testing.T) {
	payload := "[" + strings.Repeat("1,", MaxGauges) + "1]"
	if _, err := ParsePayload(payload); err == nil {
		t.Fatalf("%d gauges accepted, limit is %d", MaxGauges+1, MaxGauges)
	}
}

// Text the bitmap fonts cannot draw is dropped; a unit keeps its spacing.
func TestParsePayloadKeepsDrawableText(t *testing.T) {
	gs, err := ParsePayload(`{"label":" Temp\u00b0 ","value":1,"unit":" \u00b0C","status":"heating\u2014"}`)
	if err != nil {
		t.Fatal(err)
	}
	g := gs[0]
	if g.Label != "Temp" || g.Unit != " C" || g.Status != "heating" {
		t.Fatalf("label %q unit %q status %q", g.Label, g.Unit, g.Status)
	}
}

// A min of zero is a min of zero, even when the policy's default is not.
func TestParsePayloadKeepsExplicitZeroMin(t *testing.T) {
	gs, err := ParsePayload(`{"label":"a","value":5,"min":0,"max":10}`)
	if err != nil {
		t.Fatal(err)
	}
	pol := DefaultPolicy()
	pol.DefaultMin, pol.DefaultMax = 100, 200
	set := Set{Gauges: gs}
	v := Resolve(set, pol, set.Gauges[0].Updated)
	if got := v.Gauges[0].Fraction; got != 0.5 {
		t.Fatalf("Fraction=%v, want 0.5", got)
	}
}
