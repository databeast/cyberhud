package dashboard

import (
	displaymodes "github.com/databeast/cyberhud/display"
	"github.com/databeast/cyberhud/display/catalog"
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
