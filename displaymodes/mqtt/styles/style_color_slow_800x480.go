package styles

import (
	"github.com/databeast/cyberhud/display/feedkit"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
)

// ColorSlow800x480Style renders the MQTT message feed on a 800x480 color-slow panel.
var ColorSlow800x480Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 800, H: 480},
	p:  Params{BuildFn: buildColorSlow800x480},
}

func buildColorSlow800x480(snap feedkit.Data, ctx style.StyleContext, _ def) style.ViewData {
	return feedkit.BuildColorItemsOnly(snap, ctx, feedkit.ItemsConfig{
		Tier:       tiercatalog.TierLarge,
		PaddingPct: 2,
	})
}
