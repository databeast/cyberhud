package launch

import (
	"github.com/databeast/cyberhud/display/catalog"
)

func init() {
	catalog.Register(catalog.Definition{
		ID:       "launch",
		Title:    "Launch",
		Category: "Data",
		Scope:    "any",
		Summary:  "Runs a command while active and shows its stdout and stderr.",
		Order:    37,
		Options:  policy.Options(),
		Actions:  actions,
	})
	policy.Register("Inspect and configure the launched command.")
}
