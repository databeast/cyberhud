package catalog

import (
	"fmt"
	"sort"
	"strings"
	"sync"

	"github.com/databeast/cyberhud/display/action"
)

// OptionDefinition describes one published configuration option for a display mode.
type OptionDefinition struct {
	Key     string
	Type    string
	Summary string
	Default string
	Allowed []string
	// Group names the framework feature the option belongs to when every
	// mode carries it (a policy extension such as the border frame), for a
	// client to show apart from the mode's own options. Empty for the mode's
	// own options.
	Group string
}

// Definition describes a known display mode.
type Definition struct {
	ID       string
	Title    string
	// Scope is a free-text label (for example "any") that the console and
	// cyberhudctl report beside the mode. Nothing selects or filters by it.
	Scope    string
	Category string // UI grouping, e.g. "Attract", "System", "Data", "Clock", "Meta", "Test"
	Summary  string
	Order    int
	Options  []OptionDefinition
	// Actions are the mode's advertised actions, in priority order: position
	// 0 is the mode's primary action. The list does not change at runtime,
	// and its IDs and order are a published contract that saved bindings
	// rely on. A mode that advertises actions implements modeapi.Actor.
	Actions []action.Def
	// SkipCycle keeps the mode out of next/prev stepping. It stays in a
	// region's allowed modes, so it can still start there or be set by name.
	SkipCycle bool
}

// DocSlug is the mode's documentation page name, without the ".md": its ID
// with hyphens as underscores ("gpio-control" is "gpio_control").
func (d Definition) DocSlug() string { return strings.ReplaceAll(d.ID, "-", "_") }

var (
	definitionsMu sync.RWMutex
	definitions   = map[string]Definition{}
)

// Register publishes a display mode definition from the mode package that owns it.
func Register(def Definition) {
	def.ID = strings.ToLower(strings.TrimSpace(def.ID))
	if def.ID == "" {
		return
	}
	def.Title = strings.TrimSpace(def.Title)
	if def.Title == "" {
		def.Title = strings.ToUpper(def.ID)
	}
	def.Scope = strings.TrimSpace(def.Scope)
	def.Category = strings.TrimSpace(def.Category)
	if def.Category == "" {
		def.Category = "General"
	}
	def.Summary = strings.TrimSpace(def.Summary)
	def.Options = cloneOptions(def.Options)
	if err := validateActions(def.Actions); err != nil {
		panic(fmt.Sprintf("catalog: mode %q: %v", def.ID, err))
	}
	def.Actions = append([]action.Def(nil), def.Actions...)

	definitionsMu.Lock()
	defer definitionsMu.Unlock()
	if err := sharedLabelsAgree(def); err != nil {
		panic(fmt.Sprintf("catalog: mode %q: %v", def.ID, err))
	}
	definitions[def.ID] = def
}

// sharedLabelsAgree reports an action of def whose ID another mode also
// advertises under a different label. An action ID means one thing to a user
// binding it to the current mode, so it has one name. The caller
// holds definitionsMu.
func sharedLabelsAgree(def Definition) error {
	for _, other := range definitions {
		if other.ID == def.ID {
			continue // def replaces it
		}
		for _, a := range def.Actions {
			for _, o := range other.Actions {
				if a.ID == o.ID && a.Label != o.Label {
					return fmt.Errorf("action %q is labelled %q, but mode %q labels it %q", a.ID, a.Label, other.ID, o.Label)
				}
			}
		}
	}
	return nil
}

// SharedActions is every action ID two or more modes advertise, once each,
// with its label, in catalog order of the first mode that advertises it. A
// binding to one of these on the current mode works in each mode that
// advertises it; an action only one mode has belongs to that mode.
func SharedActions() []action.Def {
	count := map[action.ID]int{}
	for _, d := range Definitions() {
		for _, a := range d.Actions {
			count[a.ID]++
		}
	}
	var out []action.Def
	for _, a := range AllActions() {
		if count[a.ID] > 1 {
			out = append(out, a)
		}
	}
	return out
}

// AllActions is every action ID any mode advertises, once each, with its
// label, in catalog order of the first mode that advertises it. A binding to
// one of these on the current mode works in every mode that advertises it.
func AllActions() []action.Def {
	seen := map[action.ID]bool{}
	var out []action.Def
	for _, d := range Definitions() {
		for _, a := range d.Actions {
			if !seen[a.ID] {
				seen[a.ID] = true
				out = append(out, a)
			}
		}
	}
	return out
}

// Describe returns metadata for a known display mode.
func Describe(mode string) (Definition, bool) {
	mode = strings.ToLower(strings.TrimSpace(mode))
	definitionsMu.RLock()
	defer definitionsMu.RUnlock()
	d, ok := definitions[mode]
	if ok {
		d.Options = withExtensionOptions(d.Options)
		d.Actions = append([]action.Def(nil), d.Actions...)
	}
	return d, ok
}

// validateActions reports what is wrong with a mode's action list: an empty
// ID or label, an ID used twice, or an ID holding ':' or '[', which the
// binding target syntax ("<mode>:<action>", "modeAction[N]") reserves. A bad
// list is the mode package's mistake, so Register panics on it.
func validateActions(defs []action.Def) error {
	seen := make(map[action.ID]bool, len(defs))
	for i, d := range defs {
		switch {
		case strings.TrimSpace(string(d.ID)) == "":
			return fmt.Errorf("action %d: empty ID", i)
		case strings.ContainsAny(string(d.ID), ":["):
			return fmt.Errorf("action %q: ID must not contain ':' or '['", d.ID)
		case strings.TrimSpace(d.Label) == "":
			return fmt.Errorf("action %q: empty label", d.ID)
		case seen[d.ID]:
			return fmt.Errorf("action %q: ID used twice", d.ID)
		}
		seen[d.ID] = true
	}
	return nil
}

// Actions returns a mode's advertised actions in priority order, or nil for
// an unknown mode or one that advertises none.
func Actions(mode string) []action.Def {
	mode = strings.ToLower(strings.TrimSpace(mode))
	definitionsMu.RLock()
	defer definitionsMu.RUnlock()
	d, ok := definitions[mode]
	if !ok || len(d.Actions) == 0 {
		return nil
	}
	return append([]action.Def(nil), d.Actions...)
}

// cloneOptions copies options, including each Allowed list, so that neither the
// registry's copy nor a caller's copy can be changed through the other. A nil
// slice stays nil and an empty slice stays empty.
func cloneOptions(in []OptionDefinition) []OptionDefinition {
	if in == nil {
		return nil
	}
	out := make([]OptionDefinition, len(in))
	copy(out, in)
	for i := range out {
		if out[i].Allowed != nil {
			out[i].Allowed = append(make([]string, 0, len(out[i].Allowed)), out[i].Allowed...)
		}
	}
	return out
}

// Definitions returns all registered definitions ordered by priority then ID.
func Definitions() []Definition {
	definitionsMu.RLock()
	defer definitionsMu.RUnlock()
	out := make([]Definition, 0, len(definitions))
	for _, def := range definitions {
		def.Options = withExtensionOptions(def.Options)
		def.Actions = append([]action.Def(nil), def.Actions...)
		out = append(out, def)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Order != out[j].Order {
			return out[i].Order < out[j].Order
		}
		return out[i].ID < out[j].ID
	})
	return out
}

// IDs returns all registered mode IDs in priority order.
func IDs() []string {
	defs := Definitions()
	out := make([]string, 0, len(defs))
	for _, def := range defs {
		out = append(out, def.ID)
	}
	return out
}

// DescribeMany returns descriptions for the provided mode IDs in order.
func DescribeMany(modes []string) []Definition {
	out := make([]Definition, 0, len(modes))
	for _, mode := range modes {
		mode = strings.ToLower(strings.TrimSpace(mode))
		if mode == "" {
			continue
		}
		if d, ok := Describe(mode); ok {
			out = append(out, d)
			continue
		}
		out = append(out, Definition{ID: mode, Title: strings.ToUpper(mode), Scope: "display mode", Category: "General", Summary: "User-defined mode without built-in catalog metadata."})
	}
	return out
}
