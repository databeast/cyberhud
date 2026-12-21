package gauges

import (
	"github.com/databeast/cyberhud/display/modes/gauges/source"
	"github.com/databeast/cyberhud/runtime/host"
)

// store is the gauges the user has pushed. It is not saved: a value pushed
// before a restart would be shown as current when it is not, so the mode
// starts empty until its source pushes again.
var store source.Store

// now is the clock the mode stamps a push with and judges staleness by. It is
// a variable so tests can script it.
var now = host.Now
