package styles

import (
	kit "github.com/databeast/cyberhud/display/attractkit"
	"github.com/databeast/cyberhud/displaymodes/attract_hexcrack/source"
)

// Set is the mode's styles, each added where it is declared. The registry
// takes them in Set.Ordered() order.
var Set kit.StyleSetOf[source.Policy]
