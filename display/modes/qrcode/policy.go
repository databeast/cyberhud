package qrcode

import (
	"strings"
	"sync"
	"time"

	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/modes/qrcode/source"
)

// qrSnapshotter implements catalog.PolicySnapshotter for the qrcode mode, so
// `freeze policy` saves the style, dwell and the whole list of codes.
type qrSnapshotter struct{}

func (qrSnapshotter) SnapshotPolicy() map[string]interface{} {
	return GetPolicy().ToMap()
}

func (qrSnapshotter) RestorePolicy(data map[string]interface{}) error {
	p := source.DefaultPolicy()
	if s, ok := data["style"].(string); ok {
		p.Style = s
	}
	if ms, ok := toInt(data["dwell_ms"]); ok {
		p.Dwell = time.Duration(ms) * time.Millisecond
	}
	if s, ok := data["ec_level"].(string); ok {
		p.ECLevel = source.ECLevel(s)
	}
	p.Codes = source.ParseCodes(data["codes"])
	SetPolicy(p)
	return nil
}

// toInt reads a JSON number, which decodes as float64.
func toInt(v interface{}) (int, bool) {
	switch n := v.(type) {
	case int:
		return n, true
	case float64:
		return int(n), true
	}
	return 0, false
}

func init() {
	catalog.RegisterSnapshotter("qrcode", qrSnapshotter{})
}

var policyState = struct {
	sync.RWMutex
	policy source.Policy
}{
	policy: source.DefaultPolicy(),
}

// GetPolicy returns a copy of the active policy.
func GetPolicy() source.Policy {
	policyState.RLock()
	defer policyState.RUnlock()
	return clonePolicy(policyState.policy)
}

// SetPolicy replaces the active policy after normalizing it.
func SetPolicy(p source.Policy) {
	policyState.Lock()
	defer policyState.Unlock()
	policyState.policy = normalizePolicy(p)
}

// updatePolicy applies edit to the active policy under the lock, then
// normalizes the result.
func updatePolicy(edit func(*source.Policy)) {
	policyState.Lock()
	defer policyState.Unlock()
	p := clonePolicy(policyState.policy)
	edit(&p)
	policyState.policy = normalizePolicy(p)
}

// clonePolicy copies the code list, so a caller editing its copy cannot touch
// the active policy.
func clonePolicy(p source.Policy) source.Policy {
	codes := make([]source.Code, len(p.Codes))
	for i, c := range p.Codes {
		fields := make(map[string]string, len(c.Fields))
		for k, v := range c.Fields {
			fields[k] = v
		}
		codes[i] = source.Code{Label: c.Label, Kind: c.Kind, Fields: fields}
	}
	p.Codes = codes
	return p
}

// normalizePolicy clamps every value to what the mode accepts and drops codes
// that no longer validate (a hand-edited policy file, say).
func normalizePolicy(p source.Policy) source.Policy {
	d := source.DefaultPolicy()
	p.Style = strings.ToLower(strings.TrimSpace(p.Style))
	if p.Style != "" && qrRegistry.Lookup(p.Style) == nil {
		p.Style = ""
	}
	if p.Dwell < source.MinDwell || p.Dwell > source.MaxDwell {
		p.Dwell = d.Dwell
	}
	p.ECLevel = source.ECLevel(strings.ToLower(strings.TrimSpace(string(p.ECLevel))))
	if !isAllowed(string(p.ECLevel), source.AllowedECLevels) {
		p.ECLevel = d.ECLevel
	}
	kept := make([]source.Code, 0, len(p.Codes))
	for _, c := range p.Codes {
		if source.ValidateCode(c) == nil {
			kept = append(kept, c)
		}
	}
	p.Codes = kept
	return p
}

func isAllowed(value string, allowed []string) bool {
	for _, a := range allowed {
		if value == a {
			return true
		}
	}
	return false
}
