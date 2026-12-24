package source

import (
	"testing"
	"time"
)

var t0 = time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

func resolveOne(t *testing.T, payload string, pol Policy, now time.Time) ResolvedGauge {
	t.Helper()
	gs, err := ParsePayload(payload)
	if err != nil {
		t.Fatalf("ParsePayload: %v", err)
	}
	var s Store
	s.Replace(gs, t0)
	return Resolve(s.Snapshot(), pol, now).Gauges[0]
}

func TestResolveAppliesPolicyDefaults(t *testing.T) {
	pol := DefaultPolicy()
	pol.DefaultMin, pol.DefaultMax, pol.Type, pol.Accent = 25, 75, Ring, "amber"
	g := resolveOne(t, `50`, pol, t0)
	if g.Fraction != 0.5 || g.Type != Ring || g.Accent != "amber" {
		t.Fatalf("got fraction %v type %q accent %q", g.Fraction, g.Type, g.Accent)
	}
}

// A gauge's own fields win over the policy's defaults.
func TestResolveGaugeOverridesPolicy(t *testing.T) {
	g := resolveOne(t, `{"value":5,"min":0,"max":10,"type":"pie","accent":"red"}`, DefaultPolicy(), t0)
	if g.Fraction != 0.5 || g.Type != Pie || g.Accent != "red" {
		t.Fatalf("got fraction %v type %q accent %q", g.Fraction, g.Type, g.Accent)
	}
}

func TestResolveClampsFractionButShowsValue(t *testing.T) {
	g := resolveOne(t, `{"value":250,"max":100,"unit":"%"}`, DefaultPolicy(), t0)
	if g.Fraction != 1 || g.Value != "250%" {
		t.Fatalf("got fraction %v value %q", g.Fraction, g.Value)
	}
}

func TestResolveLevels(t *testing.T) {
	cases := []struct {
		name, payload string
		want          Level
	}{
		{"high calm", `{"value":69,"warn":70,"crit":90}`, LevelNormal},
		{"high at warn", `{"value":70,"warn":70,"crit":90}`, LevelWarn},
		{"high past warn", `{"value":89,"warn":70,"crit":90}`, LevelWarn},
		{"high at crit", `{"value":90,"warn":70,"crit":90}`, LevelCrit},
		{"low calm", `{"value":31,"warn_low":30,"crit_low":15}`, LevelNormal},
		{"low at warn", `{"value":30,"warn_low":30,"crit_low":15}`, LevelWarn},
		{"low at crit", `{"value":15,"warn_low":30,"crit_low":15}`, LevelCrit},
		{"no thresholds", `{"value":100}`, LevelNormal},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := resolveOne(t, c.payload, DefaultPolicy(), t0).Level; got != c.want {
				t.Fatalf("level %v, want %v", got, c.want)
			}
		})
	}
}

func TestResolveMarks(t *testing.T) {
	g := resolveOne(t, `{"value":10,"warn":70,"crit":90,"crit_low":5}`, DefaultPolicy(), t0)
	if len(g.Marks) != 3 {
		t.Fatalf("marks %v, want 3", g.Marks)
	}
	if g.Marks[0] != (Mark{At: 0.7, Level: LevelWarn}) || g.Marks[1] != (Mark{At: 0.9, Level: LevelCrit}) {
		t.Fatalf("marks %v", g.Marks)
	}
}

func TestResolveStale(t *testing.T) {
	pol := DefaultPolicy()
	pol.StaleAfter = 10 * time.Second

	fresh := resolveOne(t, `{"value":42,"unit":"%"}`, pol, t0.Add(10*time.Second))
	if fresh.Stale || fresh.Value != "42%" {
		t.Fatalf("a gauge exactly at the window is fresh: %+v", fresh)
	}
	stale := resolveOne(t, `{"value":42,"unit":"%","status":"ok"}`, pol, t0.Add(11*time.Second))
	if !stale.Stale || stale.Value != "--" || stale.Status != StaleStatus {
		t.Fatalf("a gauge past the window is stale: %+v", stale)
	}

	pol.StaleAfter = 0
	never := resolveOne(t, `{"value":42}`, pol, t0.Add(100*time.Hour))
	if never.Stale {
		t.Fatalf("stale_after_s=0 never marks stale: %+v", never)
	}
}

func TestFormatValue(t *testing.T) {
	cases := []struct {
		v, span float64
		want    string
	}{
		{204.4, 260, "204"},
		{64.25, 100, "64"},
		{21.54, 80, "21.5"},
		{0.456, 1, "0.46"},
		{-0.04, 80, "0.0"},
		{-5, 100, "-5"},
	}
	for _, c := range cases {
		if got := formatValue(c.v, c.span); got != c.want {
			t.Errorf("formatValue(%v, %v) = %q, want %q", c.v, c.span, got, c.want)
		}
	}
}

func TestResolveHistoryAsFractions(t *testing.T) {
	var s Store
	for _, v := range []float64{0, 50, 100} {
		gs, _ := ParsePayload(`{"label":"a","value":` + formatValue(v, 100) + `}`)
		s.Replace(gs, t0)
	}
	got := Resolve(s.Snapshot(), DefaultPolicy(), t0).Gauges[0].History
	if len(got) != 3 || got[0] != 0 || got[1] != 0.5 || got[2] != 1 {
		t.Fatalf("history %v", got)
	}
}
