package schedule

import (
	"github.com/databeast/cyberhud/display/catalog"
)

func init() {
	catalog.Register(catalog.Definition{
		ID:       "schedule",
		Title:    "Schedule",
		Category: "Data",
		Scope:    "any",
		Summary:  "Shows the calendar event active right now from a local or remote iCalendar (.ics) source.",
		Order:    37,
		Options:  policy.Options(),
	})
	policy.Register("Query or set the schedule calendar source and display options.")
}
