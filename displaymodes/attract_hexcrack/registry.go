package attract_hexcrack

import (
	kit "github.com/databeast/cyberhud/display/attractkit"
	"github.com/databeast/cyberhud/displaymodes/attract_hexcrack/styles"
)

// registry is the mode's style registry: every style the styles package
// declares, in kit.StyleSet order (capability, then Default, then area).
var registry = kit.NewRegistryOf(styles.Set.Ordered()...)
