package styles

import (
	"github.com/databeast/cyberhud/display/feedkit"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
)

// ColorFast240x320Style renders the MQTT message feed on a 240x320 color-fast panel.
var ColorFast240x320Style = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 320},
	p:  Params{BuildFn: buildColorFast240x320},
}

func buildColorFast240x320(snap feedkit.Data, ctx style.StyleContext, _ def) style.ViewData {
	return feedkit.BuildColorItemsOnly(snap, ctx, feedkit.ItemsConfig{
		Tier:       tiercatalog.TierNormal,
		PaddingPct: 0,
	})
}
