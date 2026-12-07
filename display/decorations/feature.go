package decorations

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/catalog/cmdutil"
)

// Feature is one mode-universal decoration whose resolved settings are S. Its
// policy is global per mode, like the rest of a mode's policy: every region
// showing the mode shares it.
type Feature[S any] struct {
	// Name identifies the decoration, e.g. "border". It keys style Defaults
	// and prefixes error messages.
	Name string

	specs  []Spec[S]
	global func() S

	mu           sync.RWMutex
	explicit     map[string]Values      // mode ID -> values the user set
	modeDefaults map[string]DefaultFunc // mode ID -> the mode's defaults
}

// New creates a decoration and registers it, so every mode's command handler
// accepts its keys and every mode's options, snapshot, and restore carry them.
// global returns the bottom layer: the settings when nothing else sets a key.
// Call it once, from a package-level var.
func New[S any](name string, global func() S, specs ...Spec[S]) *Feature[S] {
	f := &Feature[S]{
		Name:         name,
		specs:        specs,
		global:       global,
		explicit:     map[string]Values{},
		modeDefaults: map[string]DefaultFunc{},
	}
	cmdutil.RegisterKeySet(cmdutil.KeySet{Keys: f.KeyDefs, Get: f.Get, Apply: f.Set})
	catalog.RegisterPolicyExtension(catalog.PolicyExtension{
		Options:  f.Options,
		Snapshot: f.Snapshot,
		Restore:  f.Restore,
	})
	return f
}

func normalizeMode(modeID string) string {
	return strings.ToLower(strings.TrimSpace(modeID))
}

func isAuto(v string) bool {
	return strings.EqualFold(strings.TrimSpace(v), Auto)
}

// lookup returns the spec for a key name (case-insensitive).
func (f *Feature[S]) lookup(name string) (Spec[S], bool) {
	name = strings.ToLower(strings.TrimSpace(name))
	for _, s := range f.specs {
		if string(s.Key) == name {
			return s, true
		}
	}
	return Spec[S]{}, false
}

// Keys returns the decoration's keys in display order.
func (f *Feature[S]) Keys() []Key {
	out := make([]Key, len(f.specs))
	for i, s := range f.specs {
		out[i] = s.Key
	}
	return out
}

// IsKey reports whether name is one of the decoration's keys.
func (f *Feature[S]) IsKey(name string) bool {
	_, ok := f.lookup(name)
	return ok
}

// Default tags a style default as this decoration's, for a style's Params.
func (f *Feature[S]) Default(d DefaultFunc) Defaults {
	return Defaults{f.Name: d}
}

// RegisterModeDefault sets a mode's default values. A mode calls it once,
// from init. Keys the defaults leave unset fall through to the global default.
func (f *Feature[S]) RegisterModeDefault(modeID string, d DefaultFunc) {
	modeID = normalizeMode(modeID)
	if modeID == "" || d == nil {
		return
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.modeDefaults[modeID] = d
}

// Validate checks a value for a key, returning "" when it is valid (Auto
// always is) or the reason it is not.
func (f *Feature[S]) Validate(key, value string) string {
	spec, ok := f.lookup(key)
	if !ok {
		return "unknown " + f.Name + " key"
	}
	if isAuto(value) {
		return ""
	}
	_, reason := spec.normalize(value)
	return reason
}

// Set stores an explicit value for a mode's key. Auto clears it. Invalid
// values are ignored; callers validate first.
func (f *Feature[S]) Set(modeID, key, value string) {
	spec, ok := f.lookup(key)
	if !ok {
		return
	}
	modeID = normalizeMode(modeID)
	f.mu.Lock()
	defer f.mu.Unlock()
	if isAuto(value) {
		delete(f.explicit[modeID], spec.Key)
		return
	}
	v, reason := spec.normalize(value)
	if reason != "" {
		return
	}
	if f.explicit[modeID] == nil {
		f.explicit[modeID] = Values{}
	}
	f.explicit[modeID][spec.Key] = v
}

// Get returns a mode's explicit value for a key, or Auto when none is set.
func (f *Feature[S]) Get(modeID, key string) string {
	spec, ok := f.lookup(key)
	if !ok {
		return ""
	}
	f.mu.RLock()
	defer f.mu.RUnlock()
	if v, ok := f.explicit[normalizeMode(modeID)][spec.Key]; ok {
		return v
	}
	return Auto
}

// Clear returns every one of a mode's keys to Auto.
func (f *Feature[S]) Clear(modeID string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.explicit, normalizeMode(modeID))
}

// Resolve returns a mode's effective settings on a panel: explicit values
// over the active style's defaults, over the mode's defaults, over the global
// default. styleDefault is nil when the style declares none.
func (f *Feature[S]) Resolve(modeID string, styleDefault DefaultFunc, panel Panel) S {
	modeID = normalizeMode(modeID)
	f.mu.RLock()
	modeDefault := f.modeDefaults[modeID]
	user := make(Values, len(f.explicit[modeID]))
	for k, v := range f.explicit[modeID] {
		user[k] = v
	}
	f.mu.RUnlock()

	s := f.global()
	for _, layer := range []Values{call(modeDefault, panel), call(styleDefault, panel), user} {
		f.apply(&s, layer)
	}
	return s
}

// call evaluates a DefaultFunc, treating nil as setting nothing.
func call(d DefaultFunc, p Panel) Values {
	if d == nil {
		return nil
	}
	return d(p)
}

// apply writes a layer's values onto s. Values from mode or style defaults are
// normalized here, so a default written with a typo is ignored rather than
// half-applied.
func (f *Feature[S]) apply(s *S, layer Values) {
	for _, spec := range f.specs {
		raw, ok := layer[spec.Key]
		if !ok || isAuto(raw) {
			continue
		}
		if v, reason := spec.normalize(raw); reason == "" {
			spec.Set(s, v)
		}
	}
}

// KeyDefs returns the keys as command keys, for every mode's CmdHandler.
func (f *Feature[S]) KeyDefs() []cmdutil.KeyDef {
	out := make([]cmdutil.KeyDef, len(f.specs))
	for i, spec := range f.specs {
		key := string(spec.Key)
		out[i] = cmdutil.KeyDef{
			Name:     key,
			Validate: func(value string) string { return f.Validate(key, value) },
		}
	}
	return out
}

// Options returns the keys' catalog metadata. Every default is Auto: what a
// key resolves to is the display mode's decision.
func (f *Feature[S]) Options() []catalog.OptionDefinition {
	out := make([]catalog.OptionDefinition, len(f.specs))
	for i, spec := range f.specs {
		out[i] = catalog.OptionDefinition{
			Key:     string(spec.Key),
			Type:    spec.optionType(),
			Summary: spec.Summary + " auto lets the display mode decide.",
			Default: Auto,
			Allowed: spec.optionAllowed(),
		}
	}
	return out
}

// Snapshot returns a mode's explicit values as JSON-ready native types (bool,
// int, string). Keys left on Auto are omitted.
func (f *Feature[S]) Snapshot(modeID string) map[string]interface{} {
	f.mu.RLock()
	defer f.mu.RUnlock()
	out := map[string]interface{}{}
	for _, spec := range f.specs {
		v, ok := f.explicit[normalizeMode(modeID)][spec.Key]
		if !ok {
			continue
		}
		switch spec.Kind {
		case KindBool:
			out[string(spec.Key)] = v == "true"
		case KindInt:
			out[string(spec.Key)] = Atoi(v)
		default:
			out[string(spec.Key)] = v
		}
	}
	return out
}

// Restore replaces a mode's explicit values with this decoration's keys in
// data, and returns the remaining keys for the next restore in line. Invalid
// values are skipped and reported in the error; valid ones still apply.
func (f *Feature[S]) Restore(modeID string, data map[string]interface{}) (map[string]interface{}, error) {
	rest := make(map[string]interface{}, len(data))
	values := Values{}
	var bad []string
	for k, raw := range data {
		spec, ok := f.lookup(k)
		if !ok {
			rest[k] = raw
			continue
		}
		s, ok := scalarString(raw)
		if !ok {
			bad = append(bad, k)
			continue
		}
		if isAuto(s) {
			continue
		}
		v, reason := spec.normalize(s)
		if reason != "" {
			bad = append(bad, fmt.Sprintf("%s: %s", k, reason))
			continue
		}
		values[spec.Key] = v
	}

	f.mu.Lock()
	f.explicit[normalizeMode(modeID)] = values
	f.mu.Unlock()

	if len(bad) > 0 {
		sort.Strings(bad)
		return rest, fmt.Errorf("%s: invalid values ignored: %s", f.Name, strings.Join(bad, "; "))
	}
	return rest, nil
}

// scalarString converts a JSON-decoded scalar to the string form keys parse.
func scalarString(v interface{}) (string, bool) {
	switch x := v.(type) {
	case string:
		return x, true
	case bool:
		return strconv.FormatBool(x), true
	default:
		if n, ok := cmdutil.ToInt(v); ok {
			return strconv.Itoa(n), true
		}
		return "", false
	}
}
