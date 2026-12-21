package source

import (
	"math"
	"strconv"
	"strings"
	"time"

	sharedcolor "github.com/databeast/cyberhud/display/style/color"
)

// Settings is the policy as the styles use it: what to draw and how the grid
// is laid out. The defaults a gauge falls back to are already applied to the
// gauges, so they are not here.
type Settings struct {
	ShowLabels bool
	ShowValues bool
	LabelTier  LabelTier
	Accent     sharedcolor.AccentName
	Columns    int
	Rows       int
	TileGapPx  int
	PaddingPct int
}

// Mark is a threshold on a gauge's range: where along it, as a fraction, and
// how serious it is to pass.
type Mark struct {
	At    float64
	Level Level
}

// ResolvedGauge is a gauge with everything decided for this frame, so a
// style only places it: its range applied, its level and staleness judged,
// its number written out.
type ResolvedGauge struct {
	Label string
	Type  Type
	// Fraction is how far along its range the value is, 0 to 1.
	Fraction float64
	// Value is the number as drawn, with its unit; "--" when stale.
	Value string
	// Status is the gauge's note, or "STALE".
	Status string
	Accent sharedcolor.AccentName
	// Level is the most serious threshold the value has passed.
	Level Level
	// Stale means the value has not been pushed within the policy's window.
	Stale bool
	// Marks are the gauge's thresholds along its range.
	Marks []Mark
	// History is the gauge's recent values as fractions of its range,
	// oldest first.
	History []float64
}

// View is what a gauges style places: the gauges and the settings.
type View struct {
	Gauges   []ResolvedGauge
	Settings Settings
}

// StaleStatus is the status of a stale gauge.
const StaleStatus = "STALE"

// Resolve is the view of set under pol at now.
func Resolve(set Set, pol Policy, now time.Time) View {
	v := View{
		Settings: Settings{
			ShowLabels: pol.ShowLabels,
			ShowValues: pol.ShowValues,
			LabelTier:  pol.LabelTier,
			Accent:     pol.Accent,
			Columns:    pol.Columns,
			Rows:       pol.Rows,
			TileGapPx:  pol.TileGapPx,
			PaddingPct: pol.PaddingPct,
		},
		Gauges: make([]ResolvedGauge, 0, len(set.Gauges)),
	}
	for _, g := range set.Gauges {
		v.Gauges = append(v.Gauges, resolveGauge(g, set.History[g.Label], pol, now))
	}
	return v
}

func resolveGauge(g Gauge, history []float64, pol Policy, now time.Time) ResolvedGauge {
	lo, hi := pol.DefaultMin, pol.DefaultMax
	if g.Min != nil {
		lo = *g.Min
	}
	if g.Max != nil {
		hi = *g.Max
	}
	if hi <= lo {
		hi = lo + 1
	}
	frac := func(v float64) float64 { return math.Min(1, math.Max(0, (v-lo)/(hi-lo))) }

	r := ResolvedGauge{
		Label:    g.Label,
		Type:     g.Type,
		Fraction: frac(g.Value),
		Status:   g.Status,
		Accent:   g.Accent,
		Stale:    pol.StaleAfter > 0 && !g.Updated.IsZero() && now.Sub(g.Updated) > pol.StaleAfter,
	}
	if r.Type == "" {
		r.Type = pol.Type
	}
	if r.Accent == "" {
		r.Accent = pol.Accent
	}

	// Thresholds in the order they are told apart: the value passes a high
	// one by reaching it and a low one by falling to it.
	for _, t := range []struct {
		at    *float64
		high  bool
		level Level
	}{
		{g.Warn, true, LevelWarn},
		{g.Crit, true, LevelCrit},
		{g.WarnLow, false, LevelWarn},
		{g.CritLow, false, LevelCrit},
	} {
		if t.at == nil {
			continue
		}
		r.Marks = append(r.Marks, Mark{At: frac(*t.at), Level: t.level})
		if passed := (t.high && g.Value >= *t.at) || (!t.high && g.Value <= *t.at); passed && t.level > r.Level {
			r.Level = t.level
		}
	}

	r.Value = formatValue(g.Value, hi-lo) + g.Unit
	if r.Stale {
		r.Value, r.Status = "--", StaleStatus
	}

	for _, h := range history {
		r.History = append(r.History, frac(h))
	}
	return r
}

// formatValue is v written with the decimals its gauge's range calls for: a
// range of 100 or more reads in whole numbers, a smaller one in tenths, and
// a range under 10 in hundredths. The count depends only on the range, so a
// number keeps its width as it changes.
func formatValue(v, span float64) string {
	decimals := 2
	switch {
	case span >= 100:
		decimals = 0
	case span >= 10:
		decimals = 1
	}
	s := strconv.FormatFloat(v, 'f', decimals, 64)
	if strings.Trim(s, "-0.") == "" {
		return strings.TrimPrefix(s, "-") // "-0.0" reads as "0.0"
	}
	return s
}
