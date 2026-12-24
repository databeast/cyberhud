package attract_neonstreet

import (
	kit "github.com/databeast/cyberhud/display/attractkit"
	"github.com/databeast/cyberhud/displaymodes/attract_neonstreet/styles"
)

// registry is the mode's style registry: every style the styles package
// declares, in kit.StyleSet order (capability, then Default, then area).
var registry = kit.NewRegistry(styles.Set.Ordered()...)
