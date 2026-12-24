package styles

import (
	"github.com/databeast/cyberhud/display/feedkit"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
)

// ColorFast240x240Style renders the MQTT message feed on a 240x240 color-fast panel.
var ColorFast240x240Style = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 240},
	p:  Params{BuildFn: buildColorFast240x240},
}

func buildColorFast240x240(snap feedkit.Data, ctx style.StyleContext, _ def) style.ViewData {
	return feedkit.BuildColorItemsOnly(snap, ctx, feedkit.ItemsConfig{
		Tier:       tiercatalog.TierNormal,
		PaddingPct: 0,
	})
}
