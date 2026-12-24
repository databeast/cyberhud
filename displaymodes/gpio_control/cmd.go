package gpio_control

import (
	"github.com/databeast/cyberhud/display/catalog"
)

func init() {
	catalog.Register(catalog.Definition{
		ID:       "gpio-control",
		Title:    "GPIO Control",
		Category: "System",
		Summary:  "Configure GPIO header pins from the panel's buttons: set any free pin idle, an output or an input, and toggle outputs.",
		Order:    42,
		Options:  policy.Options(),
		Actions:  actions,
	})
	policy.Register("Query or set GPIO control mode configuration")
}
