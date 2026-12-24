package gpio

import (
	"github.com/databeast/cyberhud/display/catalog"
)

func init() {
	catalog.Register(catalog.Definition{
		ID:       "gpio",
		Title:    "GPIO",
		Category: "System",
		Scope:    "any",
		Summary:  "What the GPIO header is doing: driven and read pins with their levels, and which buses are up.",
		Order:    40,
		Options:  policy.Options(),
		Actions:  actions,
	})
	policy.Register("Query or set GPIO display options.")
}
