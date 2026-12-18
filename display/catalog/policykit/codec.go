// Package policykit declares a display mode's policy once, as a list of
// typed keys, and derives everything else from that list: the console command
// handler, the usage line, the catalog options, the saved-policy map, its
// restore and the fingerprint (Req 38).
//
// It imports only display/catalog and its cmdutil.
package policykit

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/databeast/cyberhud/display/catalog/cmdutil"
)

// Codec converts one policy value between its Go type and the forms it takes
// outside the mode: console text, catalog metadata and saved-policy JSON.
type Codec[V any] struct {
	// Type is the catalog option type: bool, int, float or string.
	Type string
	// Parse reads console text. Its error text is the ERR reason, so
	// validating a value and applying it cannot disagree.
	Parse func(string) (V, error)
	// Format writes console text, which is also the catalog Default.
	Format func(V) string
	// Encode is the saved-policy value, keeping today's JSON kinds.
	Encode func(V) any
	// Decode reads a saved value; a value of the wrong kind is ignored.
	Decode func(any) (V, bool)
	// Allowed is the catalog's allowed-values list, when the values are a
	// fixed set.
	Allowed []string
	// Usage is the usage-line hint, e.g. "true|false" or "6-120".
	Usage string
	// Normalize brings a stored value into range; def is the default. Nil
	// keeps values as they are.
	Normalize func(v, def V) V
}

// reason is a parse failure whose text is the console's ERR reason.
type reason string

func (r reason) Error() string { return string(r) }

// Bool is a true/false value. The console accepts true/false, yes/no, on/off
// and 1/0.
func Bool() Codec[bool] {
	return Codec[bool]{
		Type: "bool",
		Parse: func(s string) (bool, error) {
			if b, ok := cmdutil.ParseBool(s); ok {
				return b, nil
			}
			return false, reason("must be true or false")
		},
		Format:  strconv.FormatBool,
		Encode:  func(b bool) any { return b },
		Decode:  cmdutil.ToBool,
		Allowed: []string{"true", "false"},
		Usage:   "true|false",
	}
}

// Int is a whole number from min to max. Stored values are clamped.
func Int(min, max int) Codec[int] {
	c := IntAny()
	c.Parse = func(s string) (int, error) {
		n, err := parseInt(s)
		if err != nil {
			return 0, err
		}
		if n < min {
			return 0, reason(fmt.Sprintf("must be >= %d", min))
		}
		if n > max {
			return 0, reason(fmt.Sprintf("must be <= %d", max))
		}
		return n, nil
	}
	c.Usage = fmt.Sprintf("%d-%d", min, max)
	c.Normalize = func(v, _ int) int { return clamp(v, min, max) }
	return c
}

// IntMin is a whole number of at least min. Stored values below it are
// raised to it.
func IntMin(min int) Codec[int] {
	c := IntAny()
	c.Parse = func(s string) (int, error) {
		n, err := parseInt(s)
		if err != nil {
			return 0, err
		}
		if n < min {
			return 0, reason(fmt.Sprintf("must be >= %d", min))
		}
		return n, nil
	}
	c.Normalize = func(v, _ int) int { return max(v, min) }
	return c
}

// IntAny is any whole number.
func IntAny() Codec[int] {
	return Codec[int]{
		Type:   "int",
		Parse:  parseInt,
		Format: strconv.Itoa,
		Encode: func(n int) any { return n },
		Decode: cmdutil.ToInt,
		Usage:  "n",
	}
}

// Float is a number from min to max. Stored values are clamped.
func Float(min, max float64) Codec[float64] {
	return Codec[float64]{
		Type: "float",
		Parse: func(s string) (float64, error) {
			f, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
			if err != nil {
				return 0, reason("must be a number")
			}
			if f < min || f > max {
				return 0, reason(fmt.Sprintf("must be in [%.1f, %.1f]", min, max))
			}
			return f, nil
		},
		Format:    func(f float64) string { return strconv.FormatFloat(f, 'g', -1, 64) },
		Encode:    func(f float64) any { return f },
		Decode:    cmdutil.ToFloat64,
		Usage:     fmt.Sprintf("%g-%g", min, max),
		Normalize: func(v, _ float64) float64 { return clamp(v, min, max) },
	}
}

// FloatAny is any number.
func FloatAny() Codec[float64] {
	c := Float(0, 0)
	c.Parse = func(s string) (float64, error) {
		f, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
		if err != nil {
			return 0, reason("must be a number")
		}
		return f, nil
	}
	c.Usage = "float"
	c.Normalize = nil
	return c
}

// String is free text. validate returns the ERR reason for a bad value, or
// ""; nil accepts anything.
func String(validate func(string) string) Codec[string] {
	return Codec[string]{
		Type: "string",
		Parse: func(s string) (string, error) {
			s = strings.TrimSpace(s)
			if validate != nil {
				if r := validate(s); r != "" {
					return "", reason(r)
				}
			}
			return s, nil
		},
		Format: func(s string) string { return s },
		Encode: func(s string) any { return s },
		Decode: func(v any) (string, bool) { s, ok := v.(string); return s, ok },
		Usage:  "text",
	}
}

// Enum is one of a fixed set of values, compared case-insensitively. A
// stored value outside the set is replaced by the default.
func Enum[T ~string](values ...T) Codec[T] {
	allowed := make([]string, len(values))
	for i, v := range values {
		allowed[i] = string(v)
	}
	sorted := append([]string(nil), allowed...)
	sort.Strings(sorted)
	notAllowed := reason(fmt.Sprintf("must be one of [%s]", strings.Join(sorted, ", ")))
	find := func(s string) (T, bool) {
		s = strings.ToLower(strings.TrimSpace(s))
		for _, v := range values {
			if strings.ToLower(string(v)) == s {
				return v, true
			}
		}
		return "", false
	}
	return Codec[T]{
		Type: "string",
		Parse: func(s string) (T, error) {
			if v, ok := find(s); ok {
				return v, nil
			}
			return "", notAllowed
		},
		Format: func(v T) string { return string(v) },
		Encode: func(v T) any { return string(v) },
		Decode: func(a any) (T, bool) {
			s, ok := a.(string)
			if !ok {
				return "", false
			}
			return find(s)
		},
		Allowed: allowed,
		Usage:   strings.Join(allowed, "|"),
		Normalize: func(v, def T) T {
			if found, ok := find(string(v)); ok {
				return found
			}
			return def
		},
	}
}

// Font is a font key: "auto" or a font ID. A stored empty value is "auto".
func Font() Codec[string] {
	c := String(func(s string) string {
		if s == "" {
			return `must be "auto" or a registered font ID`
		}
		return ""
	})
	c.Usage = "auto|font-id"
	c.Normalize = func(v, _ string) string {
		if v = strings.TrimSpace(v); v != "" {
			return v
		}
		return "auto"
	}
	return c
}

// Substyle is a mode's sub-style key: empty (automatic) or one of names,
// case-insensitively. normalize is the registry's NormalizeSubstyle, which
// maps a value onto the registry's spelling and an unknown one to automatic.
func Substyle(names []string, normalize func(string) string) Codec[string] {
	c := String(nil)
	sorted := append([]string(nil), names...)
	sort.Strings(sorted)
	notAllowed := reason(fmt.Sprintf("must be one of [%s] (or empty for automatic)", strings.Join(sorted, ", ")))
	c.Parse = func(s string) (string, error) {
		s = strings.TrimSpace(s)
		if s == "" {
			return "", nil
		}
		for _, n := range names {
			if strings.EqualFold(n, s) {
				return normalize(s), nil
			}
		}
		return "", notAllowed
	}
	c.Allowed = append([]string(nil), names...)
	c.Usage = strings.Join(names, "|")
	c.Normalize = func(v, _ string) string { return normalize(v) }
	return c
}

// DurationMS is a duration written as whole milliseconds, from min to max.
// The key name and the integer wire value stay as they were (Req 44).
func DurationMS(min, max time.Duration) Codec[time.Duration] {
	return durationIn(time.Millisecond, min, max)
}

// DurationS is a duration written as whole seconds, from min to max.
func DurationS(min, max time.Duration) Codec[time.Duration] {
	return durationIn(time.Second, min, max)
}

// DurationMSAtLeast is a duration written as whole milliseconds, of at least
// min. A stored value below min is replaced by the default.
func DurationMSAtLeast(min time.Duration) Codec[time.Duration] {
	return durationAtLeast(time.Millisecond, min)
}

// DurationSAtLeast is a duration written as whole seconds, of at least min.
// A stored value below min is replaced by the default.
func DurationSAtLeast(min time.Duration) Codec[time.Duration] {
	return durationAtLeast(time.Second, min)
}

func durationAtLeast(unit, min time.Duration) Codec[time.Duration] {
	n := IntMin(int(min / unit))
	return Codec[time.Duration]{
		Type: "int",
		Parse: func(s string) (time.Duration, error) {
			v, err := n.Parse(s)
			return time.Duration(v) * unit, err
		},
		Format: func(d time.Duration) string { return strconv.Itoa(int(d / unit)) },
		Encode: func(d time.Duration) any { return int(d / unit) },
		Decode: func(a any) (time.Duration, bool) {
			v, ok := cmdutil.ToInt(a)
			return time.Duration(v) * unit, ok
		},
		Usage: n.Usage,
		Normalize: func(d, def time.Duration) time.Duration {
			if d < min {
				return def
			}
			return d
		},
	}
}

func durationIn(unit, min, max time.Duration) Codec[time.Duration] {
	n := Int(int(min/unit), int(max/unit))
	return Codec[time.Duration]{
		Type: "int",
		Parse: func(s string) (time.Duration, error) {
			v, err := n.Parse(s)
			return time.Duration(v) * unit, err
		},
		Format: func(d time.Duration) string { return strconv.Itoa(int(d / unit)) },
		Encode: func(d time.Duration) any { return int(d / unit) },
		Decode: func(a any) (time.Duration, bool) {
			v, ok := cmdutil.ToInt(a)
			return time.Duration(v) * unit, ok
		},
		Usage:     n.Usage,
		Normalize: func(d, _ time.Duration) time.Duration { return clamp(d, min, max) },
	}
}

func parseInt(s string) (int, error) {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		return 0, reason("must be an integer")
	}
	return n, nil
}

func clamp[T int | float64 | time.Duration](v, lo, hi T) T {
	return min(max(v, lo), hi)
}
