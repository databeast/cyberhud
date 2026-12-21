package dashboard

import (
	"github.com/databeast/cyberhud/display/catalog"
	displaymodes "github.com/databeast/cyberhud/display/modes"
)

func init() {
	catalog.Register(catalog.Definition{
		ID:       "dashboard",
		Title:    "Dashboard",
		Category: "Meta",
		Summary:  "Glanceable liveness panel showing hostname, uptime heartbeat, IP, WiFi, version, and overall health.",
		Order:    20,
		Options:  policy.Options(),
	})

	displaymodes.RegisterFactory("dashboard", newInstance)

}
