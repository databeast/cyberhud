package source

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	sharedcolor "github.com/databeast/cyberhud/display/style/color"
)

// MaxGauges is the most gauges the mode holds.
const MaxGauges = 64

// wireGauge is a gauge as a payload spells it. Value is a pointer so a gauge
// without one is an error rather than a reading of zero.
type wireGauge struct {
	Label   string   `json:"label"`
	Type    string   `json:"type"`
	Value   *float64 `json:"value"`
	Min     *float64 `json:"min"`
	Max     *float64 `json:"max"`
	Unit    string   `json:"unit"`
	Warn    *float64 `json:"warn"`
	Crit    *float64 `json:"crit"`
	WarnLow *float64 `json:"warn_low"`
	CritLow *float64 `json:"crit_low"`
	Accent  string   `json:"accent"`
	Status  string   `json:"status"`
}

// ParsePayload is the gauges a payload describes: a bare number, one gauge
// object, an array of gauge objects and numbers, or {"gauges": [...]}. Any
// field it cannot read is an error that names the gauge and the field, so a
// script's mistake shows at the console instead of as a wrong gauge.
func ParsePayload(payload string) ([]Gauge, error) {
	payload = strings.TrimSpace(payload)
	if payload == "" {
		return nil, errors.New("empty payload")
	}

	var raws []json.RawMessage
	switch payload[0] {
	case '[':
		if err := json.Unmarshal([]byte(payload), &raws); err != nil {
			return nil, fmt.Errorf("invalid JSON array: %v", err)
		}
	case '{':
		var env map[string]json.RawMessage
		if err := json.Unmarshal([]byte(payload), &env); err != nil {
			return nil, fmt.Errorf("invalid JSON object: %v", err)
		}
		list, wrapped := env["gauges"]
		if !wrapped {
			raws = []json.RawMessage{json.RawMessage(payload)}
			break
		}
		if len(env) > 1 {
			return nil, errors.New(`a payload with "gauges" can hold nothing else`)
		}
		if err := json.Unmarshal(list, &raws); err != nil {
			return nil, fmt.Errorf(`"gauges" must be an array: %v`, err)
		}
	default:
		raws = []json.RawMessage{json.RawMessage(payload)}
	}

	if len(raws) == 0 {
		return nil, errors.New("no gauges in payload")
	}
	if len(raws) > MaxGauges {
		return nil, fmt.Errorf("%d gauges is more than the limit of %d", len(raws), MaxGauges)
	}

	out := make([]Gauge, 0, len(raws))
	index := make(map[string]int, len(raws))
	for i, raw := range raws {
		g, err := parseGauge(raw, i)
		if err != nil {
			return nil, err
		}
		if first, dup := index[g.Label]; dup {
			return nil, fmt.Errorf("gauge %d: label %q is already gauge %d", i+1, g.Label, first+1)
		}
		index[g.Label] = i
		out = append(out, g)
	}
	return out, nil
}

// parseGauge is the gauge in raw, the i'th of its payload.
func parseGauge(raw json.RawMessage, i int) (Gauge, error) {
	raw = bytes.TrimSpace(raw)
	var w wireGauge
	if len(raw) > 0 && raw[0] == '{' {
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&w); err != nil {
			return Gauge{}, fmt.Errorf("gauge %d: %v", i+1, err)
		}
	} else {
		var v float64
		if err := json.Unmarshal(raw, &v); err != nil {
			return Gauge{}, fmt.Errorf("gauge %d: expected a number or an object", i+1)
		}
		w.Value = &v
	}

	g := Gauge{
		Label:   printable(w.Label),
		Min:     w.Min,
		Max:     w.Max,
		Unit:    ascii(w.Unit),
		Warn:    w.Warn,
		Crit:    w.Crit,
		WarnLow: w.WarnLow,
		CritLow: w.CritLow,
		Status:  printable(w.Status),
	}
	if g.Label == "" {
		g.Label = fmt.Sprintf("gauge-%d", i+1)
	}
	if w.Value == nil {
		return Gauge{}, fmt.Errorf("gauge %q: missing value", g.Label)
	}
	g.Value = *w.Value

	if w.Type != "" {
		t, ok := ParseType(w.Type)
		if !ok {
			return Gauge{}, fmt.Errorf("gauge %q: type %q is not one of %v", g.Label, w.Type, Types)
		}
		g.Type = t
	}
	if a := strings.ToLower(strings.TrimSpace(w.Accent)); a != "" {
		if a != string(sharedcolor.AccentNone) {
			if _, err := sharedcolor.Parse(a); err != nil {
				return Gauge{}, fmt.Errorf("gauge %q: %v", g.Label, err)
			}
		}
		g.Accent = sharedcolor.AccentName(a)
	}
	if g.Min != nil && g.Max != nil && *g.Max <= *g.Min {
		return Gauge{}, fmt.Errorf("gauge %q: max must be above min", g.Label)
	}
	return g, nil
}

// ascii is s with everything but printable ASCII removed: the bitmap fonts
// draw nothing else.
func ascii(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= 0x20 && r <= 0x7e {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// printable is ascii(s) with the ends trimmed.
func printable(s string) string { return strings.TrimSpace(ascii(s)) }
