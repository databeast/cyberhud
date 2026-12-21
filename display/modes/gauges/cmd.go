package gauges

import (
	"fmt"
	"strings"

	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/modes/gauges/source"
)

func init() {
	catalog.Register(catalog.Definition{
		ID:       "gauges",
		Title:    "Gauges",
		Category: "Data",
		Scope:    "any",
		Summary:  "Values your own scripts push, drawn as bars, dials, rings, lamps, readouts or sparklines.",
		Order:    85,
		Options:  policy.Options(),
	})
	// The sub-commands read the policy, so they are added here rather than
	// in the Spec.
	policy.Subcommand("set", handleSet)
	policy.Subcommand("update", handleUpdate)
	policy.Subcommand("get", handleGet)
	policy.Register("Push gauge values and manage the gauges display policy.")
}

// handleSet is "gauges set <payload>"; args are the words after "set". It
// replaces every gauge, and an empty payload clears them.
func handleSet(args []string) string {
	payload := strings.TrimSpace(strings.Join(args, " "))
	if payload == "" {
		store.Clear()
		return "OK gauges count=0"
	}
	gauges, err := source.ParsePayload(payload)
	if err != nil {
		return "ERR " + err.Error()
	}
	store.Replace(gauges, now())
	return fmt.Sprintf("OK gauges count=%d", len(gauges))
}

// handleUpdate is "gauges update <payload>". It replaces the gauges whose
// labels the payload names and adds the rest, leaving every other gauge as
// it was, so a script can push each reading when it changes.
func handleUpdate(args []string) string {
	payload := strings.TrimSpace(strings.Join(args, " "))
	if payload == "" {
		return "ERR usage: gauges update <payload>"
	}
	gauges, err := source.ParsePayload(payload)
	if err != nil {
		return "ERR " + err.Error()
	}
	if err := store.Update(gauges, now()); err != nil {
		return "ERR " + err.Error()
	}
	return fmt.Sprintf("OK gauges count=%d", len(store.Snapshot().Gauges))
}

// handleGet is "gauges get": the gauges as a payload.
func handleGet([]string) string {
	data, err := store.Snapshot().JSON()
	if err != nil {
		return "ERR " + err.Error()
	}
	return "OK\n" + data
}
