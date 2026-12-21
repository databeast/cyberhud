package region_test

import (
	"github.com/databeast/cyberhud/display/region"
	"github.com/databeast/cyberhud/hardware/panelcap"
)

// declared returns s with a capability, MonoSlow when it has none. Every screen
// that reaches NewVirtualDisplayFromScreens must declare one, so tests build
// their screens through this.
func declared(s region.ScreenPosition) region.ScreenPosition {
	if !s.Capability.Valid() {
		s.Capability = panelcap.MonoSlow
	}
	return s
}
