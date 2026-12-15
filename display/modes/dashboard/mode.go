package dashboard

import (
	"github.com/databeast/cyberhud/display/catalog"
	displaymodes "github.com/databeast/cyberhud/display/modes"
	"github.com/databeast/cyberhud/display/modes/dashboard/source"
)

func init() {
	catalog.Register(catalog.Definition{
		ID:       "dashboard",
		Title:    "Dashboard",
		Category: "Meta",
		Summary:  "Glanceable liveness panel showing hostname, uptime heartbeat, IP, WiFi, version, and panel name.",
		Order:    20,
		Options:  source.Policy{}.Options(),
	})

	displaymodes.RegisterFactory("dashboard", newInstance)

}
