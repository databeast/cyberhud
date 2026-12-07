package source

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/databeast/cyberhud/display/catalog"
)

const (
	// DefaultDwell is how long each code stays up before the next.
	DefaultDwell = 8 * time.Second
	// MinDwell is the shortest dwell a phone can reasonably scan in.
	MinDwell = 2 * time.Second
	// MaxDwell bounds the dwell option.
	MaxDwell = 10 * time.Minute
	// SlowPanelDwell is the shortest dwell on a slow (e-paper) panel, whose
	// refresh is too slow and too wearing to change every few seconds.
	SlowPanelDwell = 30 * time.Second
	// MaxLabelLen bounds a code's label so it can be shown on a small panel.
	MaxLabelLen = 24
)

// Policy captures the mode's runtime-configurable parameters. The configured
// codes are part of it so they persist with `freeze policy`, but they are
// edited with the add/remove/clear sub-verbs, not as key=value options.
type Policy struct {
	Style   string
	Dwell   time.Duration
	ECLevel ECLevel
	Codes   []Code
}

// DefaultPolicy returns the default policy: no codes, 8 second dwell.
func DefaultPolicy() Policy {
	return Policy{Dwell: DefaultDwell, ECLevel: ECMedium}
}

// Options lists the key=value options. The code list is not among them.
func (p Policy) Options() []catalog.OptionDefinition {
	return []catalog.OptionDefinition{
		{Key: "style", Type: "string", Summary: "Visual presentation style.", Default: "", Allowed: nil},
		{Key: "dwell_ms", Type: "int", Summary: "Milliseconds each code stays up before the next. Slow panels never go below 30000.", Default: "8000"},
		{Key: "ec_level", Type: "string", Summary: "Error correction: higher survives more damage but draws smaller modules.", Default: "medium", Allowed: AllowedECLevels},
	}
}

// Fingerprint changes when anything that affects rendering changes.
func (p Policy) Fingerprint() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s|%d|%s", p.Style, p.Dwell.Milliseconds(), p.ECLevel)
	for _, c := range p.Codes {
		fmt.Fprintf(&b, "|%s:%s", c.Label, c.Kind)
		keys := make([]string, 0, len(c.Fields))
		for k := range c.Fields {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			fmt.Fprintf(&b, ",%s=%s", k, c.Fields[k])
		}
	}
	return b.String()
}

// ToMap is the persisted form. The codes ride along as a list of plain maps so
// it survives a JSON round trip.
func (p Policy) ToMap() map[string]interface{} {
	codes := make([]interface{}, len(p.Codes))
	for i, c := range p.Codes {
		fields := make(map[string]interface{}, len(c.Fields))
		for k, v := range c.Fields {
			fields[k] = v
		}
		codes[i] = map[string]interface{}{"label": string(c.Label), "kind": string(c.Kind), "fields": fields}
	}
	return map[string]interface{}{
		"style":    p.Style,
		"dwell_ms": int(p.Dwell.Milliseconds()),
		"ec_level": string(p.ECLevel),
		"codes":    codes,
	}
}

// ParseCodes reads the "codes" value of a persisted policy map.
func ParseCodes(v interface{}) []Code {
	list, ok := v.([]interface{})
	if !ok {
		return nil
	}
	var out []Code
	for _, item := range list {
		m, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		label, _ := m["label"].(string)
		kind, _ := m["kind"].(string)
		c := Code{Label: Label(label), Kind: Kind(kind), Fields: map[string]string{}}
		if raw, ok := m["fields"].(map[string]interface{}); ok {
			for k, fv := range raw {
				if s, ok := fv.(string); ok {
					c.Fields[k] = s
				}
			}
		}
		out = append(out, c)
	}
	return out
}

// ParseDwellMS parses a dwell_ms value, reporting why it is unacceptable.
func ParseDwellMS(v string) (time.Duration, error) {
	n, err := strconv.Atoi(strings.TrimSpace(v))
	if err != nil {
		return 0, fmt.Errorf("must be an integer, got %q", v)
	}
	d := time.Duration(n) * time.Millisecond
	if d < MinDwell || d > MaxDwell {
		return 0, fmt.Errorf("must be %d-%d", MinDwell.Milliseconds(), MaxDwell.Milliseconds())
	}
	return d, nil
}

// ValidateCode checks a code against its kind without reading the host.
func ValidateCode(c Code) error {
	if strings.TrimSpace(string(c.Label)) == "" {
		return fmt.Errorf("a code needs a label")
	}
	if len(c.Label) > MaxLabelLen {
		return fmt.Errorf("label is longer than %d characters", MaxLabelLen)
	}
	for _, r := range c.Label {
		if r < 0x20 || r > 0x7e {
			return fmt.Errorf("label must be printable ASCII: the panel fonts have no other glyphs")
		}
	}
	spec, ok := LookupKind(c.Kind)
	if !ok {
		return fmt.Errorf("unknown kind %q, must be one of [%s]", c.Kind, strings.Join(KindNames(), ", "))
	}
	return spec.Validate(c.Fields)
}
