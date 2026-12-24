package styles

import (
	"github.com/databeast/cyberhud/display/feedkit"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
)

// GrayscaleFast160x80Style renders the MQTT message feed on a 160x80 grayscale-fast panel.
var GrayscaleFast160x80Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 160, H: 80},
	p:  Params{BuildFn: buildGrayscaleFast160x80},
}

func buildGrayscaleFast160x80(snap feedkit.Data, ctx style.StyleContext, _ def) style.ViewData {
	return feedkit.BuildItemsOnly(snap, ctx, feedkit.ItemsConfig{
		Tier:       tiercatalog.TierSmall,
		PaddingPct: 0,
	})
}
