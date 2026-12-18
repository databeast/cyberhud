package clock

import (
	"github.com/databeast/cyberhud/display/catalog"
)

// Handler implements modeapi.Handler for the clock mode.
type Handler struct{}

func init() {
	catalog.Register(catalog.Definition{
		ID:       "clock",
		Title:    "Clock",
		Category: "Clock",
		Summary:  "Current time, date, and weekday sized for secondary displays.",
		Order:    60,
		Options:  policy.Options(),
	})
	policy.Register("Query or set clock display options.")
}
