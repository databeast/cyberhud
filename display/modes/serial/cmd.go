package serial

import (
	"github.com/databeast/cyberhud/display/catalog"
)

func init() {
	catalog.Register(catalog.Definition{
		ID:       "serial",
		Title:    "Serial Monitor",
		Category: "Data",
		Scope:    "any",
		Summary:  "Live serial console monitor with auto-select and configurable port/baud.",
		Order:    36,
		Options:  policy.Options(),
		Actions:  actions,
	})
	policy.Register("Inspect and configure the live serial monitor.")
}
