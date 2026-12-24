package clock

import (
	"github.com/databeast/cyberhud/display/catalog"
)

func init() {
	catalog.Register(catalog.Definition{
		ID:       "clock",
		Title:    "Clock",
		Category: "Clock",
		Summary:  "Current time, date, and weekday sized for secondary displays.",
		Order:    60,
		Options:  policy.Options(),
		Actions:  actions,
	})
	policy.Register("Query or set clock display options.")
}
