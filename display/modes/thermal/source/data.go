package source

import (
	"time"

	"github.com/databeast/cyberhud/runtime/host"
)

// ThermalSnapshot captures the state of all thermal zones, and the host's
// fans, at a point in time.
type ThermalSnapshot struct {
	Zones []ZoneReading
	// Fans are the host's fans as read by host.Fans, in its order.
	Fans      []host.Fan
	Timestamp time.Time
}
