package cmdutil

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// KeyValidator validates a string value for a command option key.
// It returns an error description if the value is invalid, or "" if valid.
type KeyValidator func(value string) string

// KeyDef defines a recognized key for a command handler, including its validator
// and a getter for the current value.
type KeyDef struct {
	// Name is the key name (e.g., "style", "font").
	Name string
	// Validate checks a proposed value and returns "" if valid,
	// or a human-readable reason if invalid.
	Validate KeyValidator
}

// KeySet is a group of keys every CmdHandler accepts in addition to its own,
// with values stored per verb (mode ID) by the set's owner. It is how a
// framework feature such as the border frame gets identical keys on every mode
// without each mode declaring them.
type KeySet struct {
	// Keys returns the set's keys in display order.
	Keys func() []KeyDef
	// Get returns the current value of key for verb.
	Get func(verb, key string) string
	// Apply sets key to value for verb. Called only after validation passes.
	Apply func(verb, key, value string)
}

var universalKeySets []KeySet

// RegisterKeySet adds a key set to every CmdHandler. Call it from init.
func RegisterKeySet(ks KeySet) {
	if ks.Keys == nil || ks.Get == nil || ks.Apply == nil {
		return
	}
	universalKeySets = append(universalKeySets, ks)
}

// OnApplied is an optional package-level callback invoked after any CmdHandler
// successfully applies key=value pairs. It receives the handler's Verb (mode ID).
// The catalog package uses this to trigger PolicyStore updates centrally.
var OnApplied func(verb string)

// CmdHandler processes key=value command arguments following the uniform pattern:
//   - Zero args → return current state as "OK <verb> key1=value1 key2=value2 ..."
//   - Key=value args → validate all, apply atomically, return updated state or "ERR ..."
type CmdHandler struct {
	// Verb is the command verb (e.g., "clock", "dashboard").
	Verb string
	// Keys defines recognized option keys in display order.
	Keys []KeyDef
	// Get returns the current value for a given key name.
	// It is called to build the query response and the post-apply response.
	Get func(key string) string
	// Apply sets the value for a given key. It is called only after all
	// key=value pairs have passed validation.
	Apply func(key, value string)
	// PostApply is an optional hook called after all key=value pairs have been
	// applied successfully. It receives the applied key names and the
	// command's context, and returns additional response lines to append
	// (e.g., fitness notes). May be nil.
	PostApply func(appliedKeys []string, ctx CommandContext) []string
	// Check, when set, runs after every pair has passed its own validator and
	// before any is applied, with the handler's own pairs (universal keys
	// excluded). A non-empty result rejects the whole command as its ERR
	// reason, for rules that span keys.
	Check func(pairs []KeyValue) string
}

// KeyValue is one key=value argument of a command.
type KeyValue struct {
	Key, Value string
}

// CommandContext is what the console knows about where a command applies
// (Req 8.2): the hints of every live region running the command's mode, or of
// the one region a "display set/config <region>" names. Empty when the mode
// runs nowhere, in which case a mode reports no fitness notes.
type CommandContext struct {
	Hints []textlayout.TextHints
}

// Handle processes a set of arguments with no context. See HandleWith.
func (h *CmdHandler) Handle(args []string) string {
	return h.HandleWith(args, CommandContext{})
}

// HandleWith processes a set of arguments and returns the command response
// string. If args is empty, it returns the current state query. Otherwise it
// parses key=value pairs, validates them, applies them atomically, and passes
// ctx to PostApply.
func (h *CmdHandler) HandleWith(args []string, ctx CommandContext) string {
	if len(args) == 0 {
		return h.queryResponse()
	}

	// Parse all key=value pairs first.
	type kv struct {
		key string
		val string
	}
	pairs := make([]kv, 0, len(args))
	for _, arg := range args {
		parts := strings.SplitN(arg, "=", 2)
		if len(parts) != 2 {
			// Treat bare tokens as keys with empty values — still a parse error.
			return fmt.Sprintf("ERR unknown key %s", arg)
		}
		pairs = append(pairs, kv{key: strings.TrimSpace(parts[0]), val: strings.TrimSpace(parts[1])})
	}

	// Validate all pairs before applying any.
	owners := make([]*KeySet, len(pairs))
	for i, p := range pairs {
		def, owner, ok := h.findKey(p.key)
		if !ok {
			return fmt.Sprintf("ERR unknown key %s", p.key)
		}
		if def.Validate != nil {
			if reason := def.Validate(p.val); reason != "" {
				return fmt.Sprintf("ERR %s: %s", p.key, reason)
			}
		}
		owners[i] = owner
	}
	if h.Check != nil {
		var own []KeyValue
		for i, p := range pairs {
			if owners[i] == nil {
				own = append(own, KeyValue{Key: p.key, Value: p.val})
			}
		}
		if reason := h.Check(own); reason != "" {
			return "ERR " + reason
		}
	}

	// All valid — apply atomically.
	for i, p := range pairs {
		if owners[i] != nil {
			owners[i].Apply(h.Verb, strings.ToLower(p.key), p.val)
			continue
		}
		if h.Apply != nil {
			h.Apply(p.key, p.val)
		}
	}

	resp := h.queryResponse()

	// Invoke PostApply hook if present.
	if h.PostApply != nil {
		keys := make([]string, len(pairs))
		for i, p := range pairs {
			keys[i] = p.key
		}
		if extra := h.PostApply(keys, ctx); len(extra) > 0 {
			resp += "\n" + strings.Join(extra, "\n")
		}
	}

	// Notify the centralized policy change listener.
	if OnApplied != nil {
		OnApplied(h.Verb)
	}

	return resp
}

// queryResponse builds the "OK <verb> key1=value1 key2=value2 ..." string.
func (h *CmdHandler) queryResponse() string {
	var b strings.Builder
	b.WriteString("OK ")
	b.WriteString(h.Verb)
	for _, k := range h.Keys {
		b.WriteByte(' ')
		b.WriteString(k.Name)
		b.WriteByte('=')
		if h.Get != nil {
			b.WriteString(h.Get(k.Name))
		}
	}
	for i := range universalKeySets {
		ks := &universalKeySets[i]
		for _, k := range ks.Keys() {
			b.WriteByte(' ')
			b.WriteString(k.Name)
			b.WriteByte('=')
			b.WriteString(ks.Get(h.Verb, k.Name))
		}
	}
	return b.String()
}

// findKey looks up a KeyDef by name (case-insensitive). Universal key sets are
// searched first, so a mode cannot shadow a framework key; the owner is nil
// for the handler's own keys.
func (h *CmdHandler) findKey(name string) (KeyDef, *KeySet, bool) {
	lower := strings.ToLower(name)
	for i := range universalKeySets {
		ks := &universalKeySets[i]
		for _, k := range ks.Keys() {
			if strings.ToLower(k.Name) == lower {
				return k, ks, true
			}
		}
	}
	for _, k := range h.Keys {
		if strings.ToLower(k.Name) == lower {
			return k, nil, true
		}
	}
	return KeyDef{}, nil, false
}

// UniversalKeys returns the names of every key all handlers accept.
func UniversalKeys() []string {
	var out []string
	for _, ks := range universalKeySets {
		for _, k := range ks.Keys() {
			out = append(out, k.Name)
		}
	}
	return out
}

// AllowedValidator returns a KeyValidator that accepts only values present in the
// allowed list (case-insensitive comparison). The error message lists allowed values.
func AllowedValidator(allowed []string) KeyValidator {
	return func(value string) string {
		lower := strings.ToLower(strings.TrimSpace(value))
		for _, a := range allowed {
			if strings.ToLower(a) == lower {
				return ""
			}
		}
		sorted := make([]string, len(allowed))
		copy(sorted, allowed)
		sort.Strings(sorted)
		return fmt.Sprintf("must be one of [%s]", strings.Join(sorted, ", "))
	}
}

// SubstyleValidator returns a KeyValidator for a mode's substyle key: empty
// (automatic) or one of the mode's sub-styles, case-insensitively.
func SubstyleValidator(substyles []string) KeyValidator {
	allowed := AllowedValidator(substyles)
	return func(value string) string {
		if strings.TrimSpace(value) == "" {
			return ""
		}
		if reason := allowed(value); reason != "" {
			return reason + " (or empty for automatic)"
		}
		return ""
	}
}

// BoolValidator returns a KeyValidator that accepts boolean-like strings
// (true/false/yes/no/on/off/1/0).
func BoolValidator() KeyValidator {
	return func(value string) string {
		switch strings.ToLower(strings.TrimSpace(value)) {
		case "true", "false", "yes", "no", "on", "off", "1", "0":
			return ""
		default:
			return "must be true or false"
		}
	}
}

// ParseBool parses boolean-like strings. Returns the parsed value and
// whether the input was recognized (true/yes/on/1 → true; false/no/off/0 → false).
func ParseBool(s string) (bool, bool) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "true", "yes", "on", "1":
		return true, true
	case "false", "no", "off", "0":
		return false, true
	default:
		return false, false
	}
}

// ToInt extracts an int from a JSON-decoded interface value, accepting the
// numeric kinds a wire-format map may carry (float64, int, int64).
func ToInt(v interface{}) (int, bool) {
	switch n := v.(type) {
	case float64:
		return int(n), true
	case int:
		return n, true
	case int64:
		return int(n), true
	default:
		return 0, false
	}
}

// ToFloat64 extracts a float64 from a JSON-decoded interface value, accepting
// float64, int, and int64.
func ToFloat64(v interface{}) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	default:
		return 0, false
	}
}

// ToBool extracts a bool from a JSON-decoded interface value.
func ToBool(v interface{}) (bool, bool) {
	b, ok := v.(bool)
	return b, ok
}

// FloatRangeValidator returns a KeyValidator that accepts float values within
// the inclusive range [min, max].
func FloatRangeValidator(min, max float64) KeyValidator {
	return func(value string) string {
		f, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
		if err != nil {
			return "must be a number"
		}
		if f < min || f > max {
			return fmt.Sprintf("must be in [%.1f, %.1f]", min, max)
		}
		return ""
	}
}

// FontValidator returns a KeyValidator that accepts "auto" or any non-empty
// font ID, rejecting only the empty string.
func FontValidator() KeyValidator {
	return func(value string) string {
		if strings.TrimSpace(value) == "" {
			return "must be \"auto\" or a registered font ID"
		}
		return ""
	}
}

// IntRangeValidator returns a KeyValidator that accepts integer values in
// [min, max].
func IntRangeValidator(min, max int) KeyValidator {
	return func(value string) string {
		n, err := strconv.Atoi(strings.TrimSpace(value))
		if err != nil {
			return "must be an integer"
		}
		if n < min || n > max {
			return fmt.Sprintf("must be in [%d, %d]", min, max)
		}
		return ""
	}
}

// IntValidator returns a KeyValidator that accepts integer strings,
// optionally constrained to a minimum value.
func IntValidator(min int) KeyValidator {
	return func(value string) string {
		value = strings.TrimSpace(value)
		n := 0
		negative := false
		if len(value) == 0 {
			return "must be an integer"
		}
		start := 0
		if value[0] == '-' {
			negative = true
			start = 1
		} else if value[0] == '+' {
			start = 1
		}
		if start >= len(value) {
			return "must be an integer"
		}
		for i := start; i < len(value); i++ {
			if value[i] < '0' || value[i] > '9' {
				return "must be an integer"
			}
			n = n*10 + int(value[i]-'0')
		}
		if negative {
			n = -n
		}
		if n < min {
			return fmt.Sprintf("must be >= %d", min)
		}
		return ""
	}
}
