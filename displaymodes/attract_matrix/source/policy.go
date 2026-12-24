package source

import (
	"errors"
	"strconv"
	"strings"

	"github.com/databeast/cyberhud/display/catalog/policykit"
)

// Policy captures all runtime-configurable parameters for the matrix rain mode.
type Policy struct {
	MinSpeed       float64 // cells/second, default 1.5, must be > 0
	MaxSpeed       float64 // cells/second, default 6.0, must be > 0
	TrailLength    int     // default 16, clamped to [4, 128]
	Density        float64 // [0.1, 1.0], default 1.0
	ShowBackground bool    // default false
}

// DefaultPolicy returns the default matrix policy with all fields initialized.
func DefaultPolicy() Policy {
	return Policy{
		MinSpeed:       1.5,
		MaxSpeed:       6.0,
		TrailLength:    16,
		Density:        1.0,
		ShowBackground: false,
	}
}

// positiveSpeed is a speed above zero. A stored value at or below zero is
// replaced by the default.
func positiveSpeed() policykit.Codec[float64] {
	c := policykit.FloatAny()
	c.Parse = func(s string) (float64, error) {
		f, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
		if err != nil {
			return 0, errors.New("must be a number")
		}
		if f <= 0 {
			return 0, errors.New("must be > 0")
		}
		return f, nil
	}
	c.Normalize = func(v, def float64) float64 {
		if v <= 0 {
			return def
		}
		return v
	}
	return c
}

// trailLength accepts 1-128 at the console; stored values are clamped to
// 4-128, the shortest trail the rain renders.
func trailLength() policykit.Codec[int] {
	c := policykit.Int(1, 128)
	c.Normalize = func(v, _ int) int { return min(max(v, 4), 128) }
	return c
}

// Keys are the matrix policy's console keys.
var Keys = []policykit.Key[Policy]{
	policykit.Field("min_speed", positiveSpeed(), func(p *Policy) *float64 { return &p.MinSpeed },
		"Minimum column scroll speed in cells/second.", policykit.UsageHint("float")),
	policykit.Field("max_speed", positiveSpeed(), func(p *Policy) *float64 { return &p.MaxSpeed },
		"Maximum column scroll speed in cells/second.", policykit.UsageHint("float")),
	policykit.Field("trail_length", trailLength(), func(p *Policy) *int { return &p.TrailLength },
		"Number of trailing cells behind the lead character.", policykit.UsageHint("int")),
	policykit.Field("density", policykit.Float(0.1, 1.0), func(p *Policy) *float64 { return &p.Density },
		"Fraction of columns active, from 0.1 to 1.0.", policykit.DefaultText("1.0"), policykit.UsageHint("float")),
	policykit.Field("show_background", policykit.Bool(), func(p *Policy) *bool { return &p.ShowBackground },
		"Enable radial gradient background on color panels.", policykit.UsageHint("bool")),
}

// RepairSpeeds lowers MinSpeed to MaxSpeed when it is above it.
func RepairSpeeds(p Policy) Policy {
	if p.MinSpeed > p.MaxSpeed {
		p.MinSpeed = p.MaxSpeed
	}
	return p
}
