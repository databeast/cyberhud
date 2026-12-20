package catalog

import (
	"errors"
	"strings"
	"sync"

	"github.com/databeast/cyberhud/display/catalog/cmdutil"
)

// PolicyExtension is a framework feature whose policy every mode carries, with
// values stored per mode by the feature itself (the border frame is one). The
// catalog folds it into every mode's options, snapshot, and restore, so modes
// never handle it.
type PolicyExtension struct {
	// Group is the extension's name for a human, such as "Border". Every
	// option it adds carries it as OptionDefinition.Group.
	Group string
	// Options returns the extension's option metadata, added to every mode.
	Options func() []OptionDefinition
	// Snapshot returns the extension's persisted values for a mode.
	Snapshot func(modeID string) map[string]interface{}
	// Restore takes the extension's keys out of data, applies them to the
	// mode, and returns the remaining keys for the mode's own restore.
	Restore func(modeID string, data map[string]interface{}) (map[string]interface{}, error)
}

var (
	extensionsMu sync.RWMutex
	extensions   []PolicyExtension
)

// RegisterPolicyExtension adds a policy extension to every mode. Call it from
// init.
func RegisterPolicyExtension(ext PolicyExtension) {
	if ext.Options == nil || ext.Snapshot == nil || ext.Restore == nil {
		return
	}
	extensionsMu.Lock()
	defer extensionsMu.Unlock()
	extensions = append(extensions, ext)
}

func policyExtensions() []PolicyExtension {
	extensionsMu.RLock()
	defer extensionsMu.RUnlock()
	return append([]PolicyExtension(nil), extensions...)
}

// withExtensionOptions returns a mode's options followed by every extension's,
// each tagged with its extension's group.
func withExtensionOptions(opts []OptionDefinition) []OptionDefinition {
	out := cloneOptions(opts)
	for _, ext := range policyExtensions() {
		for _, o := range cloneOptions(ext.Options()) {
			if o.Group == "" {
				o.Group = ext.Group
			}
			out = append(out, o)
		}
	}
	return out
}

// extendedSnapshotter adds the policy extensions to a mode's own snapshotter.
type extendedSnapshotter struct {
	modeID string
	inner  PolicySnapshotter
}

func (s extendedSnapshotter) SnapshotPolicy() map[string]interface{} {
	out := map[string]interface{}{}
	for k, v := range s.inner.SnapshotPolicy() {
		out[k] = v
	}
	for _, ext := range policyExtensions() {
		for k, v := range ext.Snapshot(s.modeID) {
			out[k] = v
		}
	}
	return out
}

func (s extendedSnapshotter) RestorePolicy(data map[string]interface{}) error {
	var errs []error
	rest := data
	for _, ext := range policyExtensions() {
		var err error
		rest, err = ext.Restore(s.modeID, rest)
		if err != nil {
			errs = append(errs, err)
		}
	}
	if err := s.inner.RestorePolicy(rest); err != nil {
		errs = append(errs, err)
	}
	return errors.Join(errs...)
}

// isDefined reports whether a mode ID has a registered definition.
func isDefined(modeID string) bool {
	definitionsMu.RLock()
	defer definitionsMu.RUnlock()
	_, ok := definitions[modeID]
	return ok
}

// generatedCommand returns a command for a defined mode that registered none,
// so the universal keys (and nothing else) can be set on it. It reports false
// when there is nothing such a command could set.
func generatedCommand(verb string) (CommandDefinition, bool) {
	if !isDefined(verb) || len(cmdutil.UniversalKeys()) == 0 {
		return CommandDefinition{}, false
	}
	h := &cmdutil.CmdHandler{Verb: verb}
	return CommandDefinition{
		Verb:    verb,
		Summary: "Query or set " + verb + " display options.",
		Usage:   verb + " [" + strings.Join(cmdutil.UniversalKeys(), "=<value>] [") + "=<value>]",
		Handle:  h.Handle,
	}, true
}
