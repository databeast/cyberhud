package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
)

// gauge is a named gauges style for one capability, at any size.
func gauge(name string, c style.Capability, labelTier tiercatalog.Tier) def {
	return def{
		id: style.ID{Named: name, Cap: c, W: 1, H: 1},
		p:  Params{LabelTier: labelTier, TileGapPx: 1},
	}
}

var (
	GaugesDefaultStyle       = gauge("gauges-default", style.MonoFast, tiercatalog.TierNormal)
	GaugesMonoSlowStyle      = gauge("gauges-mono-slow", style.MonoSlow, tiercatalog.TierSmall)
	GaugesMonoFastStyle      = gauge("gauges-mono-fast", style.MonoFast, tiercatalog.TierNormal)
	GaugesGrayscaleSlowStyle = gauge("gauges-grayscale-slow", style.GrayscaleSlow, tiercatalog.TierSmall)
	GaugesGrayscaleFastStyle = gauge("gauges-grayscale-fast", style.GrayscaleFast, tiercatalog.TierNormal)
	GaugesColorSlowStyle     = gauge("gauges-color-slow", style.ColorSlow, tiercatalog.TierSmall)
	GaugesColorFastStyle     = gauge("gauges-color-fast", style.ColorFast, tiercatalog.TierNormal)
)
