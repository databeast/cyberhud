package gpio_control

import (
	"github.com/databeast/cyberhud/display/catalog"
)

func init() {
	catalog.Register(catalog.Definition{
		ID:       "gpio-control",
		Title:    "GPIO Control",
		Category: "System",
		Summary:  "Interactive mode for toggling GPIO pins. Navigate with up/down, toggle with primary button.",
		Order:    42,
		Options:  policy.Options(),
		Actions:  actions,
	})
	policy.Register("Query or set GPIO control mode configuration")
}
