package attract_frontpanel

import (
	"github.com/databeast/cyberhud/display/modes/attract_frontpanel/styles"
	kit "github.com/databeast/cyberhud/display/modes/attractkit"
)

// registry is the mode's style registry: every style the styles package
// declares, in kit.StyleSet order (capability, then Default, then area).
var registry = kit.NewRegistry(styles.Set.Ordered()...)
