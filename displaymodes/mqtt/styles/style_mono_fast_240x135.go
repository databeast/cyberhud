package styles

import (
	"github.com/databeast/cyberhud/display/feedkit"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
)

// MonoFast240x135Style renders the MQTT message feed on a 240x135 mono-fast panel.
var MonoFast240x135Style = def{
	id: style.ID{Cap: style.MonoFast, W: 240, H: 135},
	p:  Params{BuildFn: buildMonoFast240x135},
}

func buildMonoFast240x135(snap feedkit.Data, ctx style.StyleContext, _ def) style.ViewData {
	return feedkit.BuildItemsOnly(snap, ctx, feedkit.ItemsConfig{
		Tier:       tiercatalog.TierNormal,
		PaddingPct: 0,
	})
}
