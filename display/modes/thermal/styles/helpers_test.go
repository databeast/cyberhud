package styles

import (
	"testing"

	"github.com/databeast/cyberhud/display/modes/thermal/source"
)

// TestFormatTempUnit covers the unit policy key: Celsius and Fahrenheit output.
func TestFormatTempUnit(t *testing.T) {
	cases := []struct {
		c    float64
		unit source.TempUnit
		want string
	}{
		{0, source.Celsius, "0.0C"},
		{45.25, source.Celsius, "45.2C"},
		{0, source.Fahrenheit, "32.0F"},
		{100, source.Fahrenheit, "212.0F"},
		{-40, source.Fahrenheit, "-40.0F"},
	}
	for _, tc := range cases {
		if got := formatTemp(tc.c, tc.unit); got != tc.want {
			t.Errorf("formatTemp(%v, %q) = %q, want %q", tc.c, tc.unit, got, tc.want)
		}
	}
}
