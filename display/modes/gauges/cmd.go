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
		Summary:  "User-supplied progress bars, rings, and dials rendered as panel widgets.",
		Order:    85,
		Options:  policy.Options(),
	})
	// The set sub-command reads the policy, so it is added here rather than
	// in the Spec.
	policy.Subcommand("set", handleSet)
	policy.Subcommand("get", handleGet)
	policy.Register("Manage user-supplied gauge data and display policy.")
}

// handleSet is "gauges set <payload>"; args are the words after "set". An
// empty payload clears the gauges.
func handleSet(args []string) string {
	payload := strings.TrimSpace(strings.Join(args, " "))
	if payload == "" {
		SetSnapshot(source.GaugeSet{})
		return "OK gauges count=0"
	}
	snap, err := source.ParsePayload(payload, PolicySnapshot())
	if err != nil {
		return fmt.Sprintf("ERR %s", err.Error())
	}
	SetSnapshot(snap)
	return fmt.Sprintf("OK gauges count=%d", len(snap.Gauges))
}

// handleGet is "gauges get": the current payload.
func handleGet([]string) string {
	data, err := source.SerializeSnapshot(sourceSnapshot())
	if err != nil {
		return fmt.Sprintf("ERR %s", err.Error())
	}
	return "OK\n" + data
}
