package source

import (
	"encoding/json"
	"fmt"
	"time"

	sharedcolor "github.com/databeast/cyberhud/display/style/color"
)

// Gauge is one gauge as the user pushed it. A field the payload left out is
// zero or nil, and takes the policy's default when the gauge is resolved, so
// changing a default changes every gauge that did not set its own.
type Gauge struct {
	// Label names the gauge on the panel.
	Label string `json:"label"`
	// Type is how the gauge is drawn; empty takes the policy's type.
	Type Type `json:"type,omitempty"`
	// Value is the reading, in the gauge's own units.
	Value float64 `json:"value"`
	// Min and Max are the ends of the gauge's range; nil takes the policy's
	// default_min and default_max.
	Min *float64 `json:"min,omitempty"`
	Max *float64 `json:"max,omitempty"`
	// Unit follows the number on the panel, exactly as written ("C", " MB").
	Unit string `json:"unit,omitempty"`
	// Warn and Crit are the values at or above which the gauge is in warning
	// or critical state.
	Warn *float64 `json:"warn,omitempty"`
	Crit *float64 `json:"crit,omitempty"`
	// WarnLow and CritLow are the values at or below which it is.
	WarnLow *float64 `json:"warn_low,omitempty"`
	CritLow *float64 `json:"crit_low,omitempty"`
	// Accent is the gauge's color; empty takes the policy's accent.
	Accent sharedcolor.AccentName `json:"accent,omitempty"`
	// Status is a short note shown beside the value when it fits.
	Status string `json:"status,omitempty"`

	// Updated is when the value was last pushed.
	Updated time.Time `json:"-"`
}

// Set is the pushed gauges in display order, with each one's recent values.
type Set struct {
	Gauges []Gauge `json:"gauges"`

	// History is the recent raw values of each gauge by label, oldest first.
	History map[string][]float64 `json:"-"`
}

// JSON is the set as the payload that would push it again.
func (s Set) JSON() (string, error) {
	if s.Gauges == nil {
		s.Gauges = []Gauge{}
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return "", fmt.Errorf("serialize gauges: %v", err)
	}
	return string(data), nil
}
