package zmq

import (
	"github.com/databeast/cyberhud/display/catalog"
)

func init() {
	catalog.Register(catalog.Definition{
		ID:       "zmq",
		Title:    "ZMQ Monitor",
		Category: "Data",
		Summary:  "Live ZeroMQ message stream with JSON field filtering.",
		Order:    37,
		Options:  policy.Options(),
		Actions:  actions,
	})
	policy.Register("Query or set ZMQ display mode options.")
}
