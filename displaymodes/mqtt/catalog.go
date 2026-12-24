package mqtt

import (
	"github.com/databeast/cyberhud/display/catalog"
)

func init() {
	catalog.Register(catalog.Definition{
		ID:       "mqtt",
		Title:    "MQTT Monitor",
		Category: "Data",
		Summary:  "Live MQTT message stream with JSON field filtering.",
		Order:    38,
		Options:  policy.Options(),
		Actions:  actions,
	})
	policy.Register("Query or set MQTT display mode options.")
}
