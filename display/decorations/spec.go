package decorations

import (
	"fmt"
	"strconv"
	"strings"
)

// Kind is how a key's value is parsed, validated, and persisted.
type Kind int

const (
	KindBool      Kind = iota // "true" / "false"
	KindEnum                  // one of Allowed()
	KindInt                   // integer in [Min, Max]
	KindColorList             // "none", or MinItems..MaxItems comma-separated names from Allowed()
)

// Spec describes one key of a decoration whose resolved settings are S. A
// decoration's table of Specs is the single definition every operation reads:
// validation, apply, query, option metadata, persistence.
type Spec[S any] struct {
	Key     Key
	Kind    Kind
	Summary string
	// Allowed lists the accepted values of a KindEnum key, or the accepted
	// names of a KindColorList key.
	Allowed func() []string
	// Min and Max bound a KindInt key.
	Min, Max int
	// MinItems and MaxItems bound a KindColorList key. Zero means 2 and 8.
	MinItems, MaxItems int
	// Set applies a canonical value to resolved settings.
	Set func(s *S, v string)
}

// normalize returns value in canonical form, or a reason it is invalid. It
// does not accept Auto; callers handle that before normalizing.
func (s Spec[S]) normalize(value string) (string, string) {
	v := strings.ToLower(strings.TrimSpace(value))
	switch s.Kind {
	case KindBool:
		switch v {
		case "true", "yes", "on", "1":
			return "true", ""
		case "false", "no", "off", "0":
			return "false", ""
		}
		return "", "must be true, false, or auto"
	case KindEnum:
		allowed := s.Allowed()
		for _, a := range allowed {
			if v == a {
				return v, ""
			}
		}
		return "", fmt.Sprintf("must be one of [%s, %s]", strings.Join(allowed, ", "), Auto)
	case KindInt:
		n, err := strconv.Atoi(v)
		if err != nil {
			return "", "must be an integer or auto"
		}
		if n < s.Min || n > s.Max {
			return "", fmt.Sprintf("must be in [%d, %d] or auto", s.Min, s.Max)
		}
		return strconv.Itoa(n), ""
	case KindColorList:
		if v == "none" {
			return v, ""
		}
		lo, hi := s.MinItems, s.MaxItems
		if lo <= 0 {
			lo = 2
		}
		if hi <= 0 {
			hi = 8
		}
		parts := strings.Split(v, ",")
		if len(parts) < lo || len(parts) > hi {
			return "", fmt.Sprintf("must be none or %d-%d comma-separated colors", lo, hi)
		}
		allowed := s.Allowed()
		for i, p := range parts {
			p = strings.TrimSpace(p)
			if !contains(allowed, p) {
				return "", fmt.Sprintf("unknown color %q; colors are [%s]", p, strings.Join(allowed, ", "))
			}
			parts[i] = p
		}
		return strings.Join(parts, ","), ""
	}
	return "", "unsupported key"
}

// optionType is the catalog Type string for a key's kind.
func (s Spec[S]) optionType() string {
	switch s.Kind {
	case KindBool:
		return "bool"
	case KindInt:
		return "int"
	default:
		return "string"
	}
}

// optionAllowed is the catalog Allowed list for a key, including Auto.
func (s Spec[S]) optionAllowed() []string {
	switch s.Kind {
	case KindBool:
		return []string{"true", "false", Auto}
	case KindEnum:
		return append(s.Allowed(), Auto)
	default:
		return nil
	}
}

// ColorList splits a canonical KindColorList value into names; "none" is
// empty. Settings types use it in their Set functions.
func ColorList(v string) []ColorName {
	if v == "none" || v == "" {
		return nil
	}
	parts := strings.Split(v, ",")
	out := make([]ColorName, len(parts))
	for i, p := range parts {
		out[i] = ColorName(p)
	}
	return out
}

// Atoi parses a canonical KindInt value. Settings types use it in their Set
// functions; a canonical value always parses.
func Atoi(v string) int {
	n, _ := strconv.Atoi(v)
	return n
}

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}
