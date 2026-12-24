package styles

import (
	"github.com/databeast/cyberhud/display/feedkit"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
)

// ColorFast800x480Style renders the MQTT message feed on a 800x480 color-fast panel.
var ColorFast800x480Style = def{
	id: style.ID{Cap: style.ColorFast, W: 800, H: 480},
	p:  Params{BuildFn: buildColorFast800x480},
}

func buildColorFast800x480(snap feedkit.Data, ctx style.StyleContext, _ def) style.ViewData {
	return feedkit.BuildColorItemsOnly(snap, ctx, feedkit.ItemsConfig{
		Tier:       tiercatalog.TierLarge,
		PaddingPct: 0,
	})
}
